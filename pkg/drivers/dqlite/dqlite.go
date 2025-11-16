//go:build cgo
// +build cgo

package dqlite

import (
	"context"
	"database/sql"
	"os"
	"sync"

	"github.com/canonical/go-dqlite/v3/app"
	"github.com/g00ntar/kine/pkg/drivers"
	"github.com/g00ntar/kine/pkg/drivers/generic"
	"github.com/g00ntar/kine/pkg/logstructured"
	"github.com/g00ntar/kine/pkg/logstructured/sqllog"
	"github.com/g00ntar/kine/pkg/server"
	"github.com/g00ntar/kine/pkg/util"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
)

var (
	schema = []string{
		`CREATE TABLE IF NOT EXISTS kine
			(
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name INTEGER,
				created INTEGER,
				deleted INTEGER,
				create_revision INTEGER,
				prev_revision INTEGER,
				lease INTEGER,
				value BLOB,
				old_value BLOB
			)`,
		`CREATE INDEX IF NOT EXISTS kine_name_index ON kine (name)`,
		`CREATE INDEX IF NOT EXISTS kine_name_id_index ON kine (name,id)`,
		`CREATE INDEX IF NOT EXISTS kine_id_deleted_index ON kine (id,deleted)`,
		`CREATE INDEX IF NOT EXISTS kine_prev_revision_index ON kine (prev_revision)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS kine_name_prev_revision_uindex ON kine (name, prev_revision)`,
	}
	dqliteAppInstance *app.App
	dqliteAppLock     sync.Mutex
)

func New(ctx context.Context, wg *sync.WaitGroup, cfg *drivers.Config) (bool, server.Backend, error) {
	dataDir := cfg.DataSourceName
	if dataDir == "" {
		dataDir = "./db/dqlite"
		if err := os.MkdirAll(dataDir, 0700); err != nil {
			return false, nil, errors.Wrap(err, "failed to create data directory")
		}
	}

	// Create and initialize dqlite app once
	dqliteAppLock.Lock()
	if dqliteAppInstance == nil {
		var err error
		dqliteAppInstance, err = app.New(dataDir)
		if err != nil {
			dqliteAppLock.Unlock()
			return false, nil, errors.Wrap(err, "failed to create dqlite app")
		}

		// Wait for the app to be ready
		if err := dqliteAppInstance.Ready(ctx); err != nil {
			dqliteAppInstance.Close()
			dqliteAppInstance = nil
			dqliteAppLock.Unlock()
			return false, nil, errors.Wrap(err, "dqlite app not ready")
		}
	}
	dqliteAppLock.Unlock()

	// Open the database using the dqlite app
	db, err := dqliteAppInstance.Open(ctx, "kine")
	if err != nil {
		return false, nil, errors.Wrap(err, "failed to open dqlite database")
	}

	// Setup cleanup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		logrus.Infof("Closing dqlite connections...")
		if err := db.Close(); err != nil {
			logrus.Errorf("Failed to close dqlite database: %v", err)
		}
	}()

	// Create a generic dialect manually since we can't use generic.Open with dqlite's app.Open
	dialect := &generic.Generic{
		DB: db,
	}

	// Configure the dialect with SQL statements (these are set by generic.Open normally)
	// We initialize them manually here
	dialect.GetCurrentSQL = "SELECT * FROM kine WHERE name >= ? ORDER BY name ASC"
	dialect.LastInsertID = true
	dialect.GetSizeSQL = `SELECT SUM(pgsize) FROM dbstat`
	dialect.CompactSQL = `
		DELETE FROM kine AS kv
		WHERE
			kv.id IN (
				SELECT kp.prev_revision AS id
				FROM kine AS kp
				WHERE
					kp.name != 'compact_rev_key' AND
					kp.prev_revision != 0 AND
					kp.id <= ?
				UNION
				SELECT kd.id AS id
				FROM kine AS kd
				WHERE
					kd.deleted != 0 AND
					kd.id <= ?
			)`
	dialect.TranslateErr = func(err error) error {
		if err != nil && err.Error() == "UNIQUE constraint failed: kine.name, kine.prev_revision" {
			return server.ErrKeyExists
		}
		return err
	}
	dialect.ErrCode = func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}

	if err := setup(dialect.DB); err != nil {
		return false, nil, errors.Wrap(err, "setup db")
	}

	dialect.Migrate(context.Background())
	
	// Dqlite provides leader election, so return true for leaderElect
	return true, logstructured.New(sqllog.New(dialect, cfg.CompactInterval, cfg.CompactIntervalJitter, cfg.CompactTimeout, cfg.CompactMinRetain, cfg.CompactBatchSize, cfg.PollBatchSize)), nil
}

func setup(db *sql.DB) error {
	logrus.Infof("Configuring dqlite database table schema and indexes, this may take a moment...")

	for _, stmt := range schema {
		logrus.Tracef("SETUP EXEC : %v", util.Stripped(stmt))
		_, err := db.Exec(stmt)
		if err != nil {
			return err
		}
	}

	logrus.Infof("Database tables and indexes are up to date")
	return nil
}

func init() {
	drivers.Register("dqlite", New)
}
