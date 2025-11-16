//go:build !cgo
// +build !cgo

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/g00ntar/kine/pkg/drivers"
	"github.com/g00ntar/kine/pkg/drivers/generic"
	"github.com/g00ntar/kine/pkg/server"
)

var errNoCgo = errors.New("this binary is built without CGO, sqlite is disabled")

func New(_ context.Context, _ *sync.WaitGroup, _ *drivers.Config) (bool, server.Backend, error) {
	return false, nil, errNoCgo
}

func NewVariant(_ context.Context, _ *sync.WaitGroup, _ string, cfg *drivers.Config) (server.Backend, *generic.Generic, error) {
	return nil, nil, errNoCgo
}

func setup(db *sql.DB) error {
	return errNoCgo
}

func init() {
	drivers.Register("sqlite", New)
	drivers.SetDefault("sqlite")
}
