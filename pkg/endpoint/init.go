package endpoint

import (
	// Import all the default drivers
	_ "github.com/g00ntar/kine/pkg/drivers/http"
	_ "github.com/g00ntar/kine/pkg/drivers/mysql"
	_ "github.com/g00ntar/kine/pkg/drivers/nats"
	_ "github.com/g00ntar/kine/pkg/drivers/pgsql"
	_ "github.com/g00ntar/kine/pkg/drivers/sqlite"
)
