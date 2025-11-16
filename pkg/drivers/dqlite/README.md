# Dqlite Driver for Kine

This package implements a dqlite driver for Kine, providing distributed SQLite with Raft-based replication and leader election.

## Features

- **Distributed SQLite**: Uses dqlite to replicate SQLite databases across a cluster
- **Built-in Leader Election**: Dqlite provides automatic leader election via Raft consensus
- **High Availability**: Automatic failover when the leader fails
- **ACID Compliance**: Full ACID transactions across the cluster

## Requirements

- CGO enabled (`CGO_ENABLED=1`)
- C compiler (gcc or clang)
- **dqlite C library** and its dependencies must be installed

### Installing dqlite

On Ubuntu/Debian:
```bash
sudo add-apt-repository -y ppa:dqlite/stable
sudo apt install libdqlite-dev
```

On other systems, you'll need to build dqlite from source. See [dqlite installation instructions](https://github.com/canonical/dqlite#build).

## Usage

To use the dqlite driver with Kine, specify the endpoint with the `dqlite://` scheme:

```bash
kine --endpoint="dqlite:///path/to/data/directory"
```

If no path is specified, it defaults to `./db/dqlite`.

## Configuration

The dqlite driver uses the `DataSourceName` from the driver config as the data directory path. The driver will:

1. Create the data directory if it doesn't exist
2. Initialize a dqlite app instance
3. Wait for the app to be ready
4. Open a database named "kine"
5. Set up the required schema and indexes

## Build Tags

This driver requires CGO and uses the build tag `//go:build cgo`. Make sure to enable CGO when building:

```bash
CGO_ENABLED=1 go build
```

## Implementation Notes

- The driver registers itself as "dqlite" in the drivers registry
- Returns `true` for `leaderElect` since dqlite provides its own leader election
- Uses a singleton dqlite app instance to manage the cluster
- Implements the same schema as other SQL-based drivers (SQLite, MySQL, PostgreSQL)

## Limitations

- **Production Readiness**: This is an initial implementation and may require additional testing and optimization for production use
- **Cluster Configuration**: The current implementation creates a single-node cluster. For multi-node clusters, additional configuration options would need to be added
- **Network Configuration**: The driver uses default dqlite app settings. For custom network addresses or TLS, the `app.New()` call would need additional options

## Future Improvements

1. Add support for cluster membership configuration
2. Add TLS support for inter-node communication
3. Add metrics and monitoring specific to dqlite
4. Optimize connection pooling for dqlite's architecture
5. Add configuration options for dqlite-specific parameters (voters, standbys, etc.)

## See Also

- [go-dqlite](https://github.com/canonical/go-dqlite) - The underlying dqlite Go bindings
- [dqlite](https://github.com/canonical/dqlite) - The dqlite C library
