package db

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/mattn/go-sqlite3"
)

const sqliteDefaultMaxConns = 8

// sqliteConnMaxIdleTime is how long an idle SQLite connection stays open. A
// new connection re-runs the DSN pragmas, reads the schema again and starts
// with an empty page cache, so connections are kept across bursts of queries,
// and are closed only after this long without use to give their memory back.
const sqliteConnMaxIdleTime = 5 * time.Minute

type DB struct {
	*sql.DB
	URI     ConnectionURI
	onClose func() error

	replicas       []*sql.DB
	replicaIdx     uint32
	replicaOnClose []func() error
}

func (db *DB) getReplica() *sql.DB {
	n := len(db.replicas)
	if n == 0 {
		return db.DB
	}
	i := atomic.AddUint32(&db.replicaIdx, 1)
	return db.replicas[int(i)%n]
}

var db = &DB{}
var Dialect DBDialect

var BooleanFalse string
var BooleanTrue string
var CurrentTimestamp string
var FnJSONGroupArray string
var FnJSONObject string
var FnMax string
var NewAdvisoryLock func(names ...string) AdvisoryLock
var InStringValues func(values []string) (query string, args []any)

var connUri, dsnModifiers = func() (ConnectionURI, []DSNModifier) {
	uri, err := ParseConnectionURI(config.DatabaseURI)
	if err != nil {
		log.Fatalf("[db] failed to parse uri: %v\n", err)
	}

	Dialect = uri.Dialect
	dsnModifiers := []DSNModifier{}

	switch Dialect {
	case DBDialectSQLite:
		BooleanFalse = "0"
		BooleanTrue = "1"
		CurrentTimestamp = "unixepoch()"
		FnJSONGroupArray = "json_group_array"
		FnJSONObject = "json_object"
		FnMax = "max"
		NewAdvisoryLock = sqliteNewAdvisoryLock
		InStringValues = sqliteInStringValues

		dsnModifiers = append(dsnModifiers, func(u *url.URL, q *url.Values) {
			u.Scheme = "file"
		})
	case DBDialectPostgres:
		BooleanFalse = "false"
		BooleanTrue = "true"
		CurrentTimestamp = "current_timestamp"
		FnJSONGroupArray = "json_agg"
		FnJSONObject = "json_build_object"
		FnMax = "greatest"
		NewAdvisoryLock = postgresNewAdvisoryLock
		InStringValues = postgresInStringValues

	default:
		log.Fatalf("[db] unsupported dialect: %v\n", Dialect)
	}

	return uri, dsnModifiers
}()

type dbExec func(query string, args ...any) (sql.Result, error)
type dbQuery func(query string, args ...any) (*sql.Rows, error)
type dbQueryRow func(query string, args ...any) *sql.Row
type Executor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

var getExec = func(db Executor) dbExec {
	if Dialect == DBDialectPostgres {
		return func(query string, args ...any) (sql.Result, error) {
			return db.Exec(adaptQuery(query), args...)
		}
	}

	return func(query string, args ...any) (r sql.Result, err error) {
		err = RetryOnBusy(func() error {
			r, err = db.Exec(query, args...)
			return err
		})
		return r, err
	}
}

var busyRetryCount = 2
var busyRetryDelay = 2 * time.Second

// RetryOnBusy runs fn, and runs it again if it fails with SQLITE_BUSY. Use it
// for a write that does not go through Exec. fn must be safe to run again.
func RetryOnBusy(fn func() error) error {
	err := fn()
	if Dialect == DBDialectPostgres {
		return err
	}
	for retryLeft := busyRetryCount; err != nil && retryLeft > 0; retryLeft-- {
		var e sqlite3.Error
		if !errors.As(err, &e) || e.Code != sqlite3.ErrBusy {
			return err
		}
		time.Sleep(busyRetryDelay)
		err = fn()
	}
	return err
}

var Exec = getExec(db)

func Query(query string, args ...any) (*sql.Rows, error) {
	return db.getReplica().Query(adaptQuery(query), args...)
}

func QueryRow(query string, args ...any) *sql.Row {
	return db.getReplica().QueryRow(adaptQuery(query), args...)
}

// QueryPrimary runs the query on the primary database. Use it for a write that
// returns rows, for example an upsert with RETURNING.
func QueryPrimary(query string, args ...any) (*sql.Rows, error) {
	return db.DB.Query(adaptQuery(query), args...)
}

type dbExecutor struct{}

func (e dbExecutor) Exec(query string, args ...any) (sql.Result, error) {
	return Exec(query, args...)
}

func (e dbExecutor) Query(query string, args ...any) (*sql.Rows, error) {
	return Query(query, args...)
}

func (e dbExecutor) QueryRow(query string, args ...any) *sql.Row {
	return QueryRow(query, args...)
}

var execturor = dbExecutor{}

func GetDB() *dbExecutor {
	return &execturor
}

type Tx struct {
	tx   *sql.Tx
	exec dbExec
}

func (tx *Tx) Commit() error {
	return tx.tx.Commit()
}

func (tx *Tx) Exec(query string, args ...any) (sql.Result, error) {
	return tx.exec(query, args...)
}

func (tx *Tx) Query(query string, args ...any) (*sql.Rows, error) {
	return tx.tx.Query(adaptQuery(query), args...)
}

func (tx *Tx) QueryRow(query string, args ...any) *sql.Row {
	return tx.tx.QueryRow(adaptQuery(query), args...)
}

func (tx *Tx) Rollback() error {
	return tx.tx.Rollback()
}

func Begin() (*Tx, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	return &Tx{tx: tx, exec: getExec(tx)}, nil
}

func Ping() {
	err := db.Ping()
	if err != nil {
		log.Fatalf("[db] failed to ping: %v\n", err)
	}
	one := 0
	row := db.QueryRow(adaptQuery("SELECT 1"))
	if err := row.Scan(&one); err != nil {
		log.Fatalf("[db] failed to query: %v\n", err)
	}
	for i, replica := range db.replicas {
		if err := replica.Ping(); err != nil {
			log.Fatalf("[db] failed to ping replica[%d]: %v\n", i, err)
		}
		row := replica.QueryRow(adaptQuery("SELECT 1"))
		if err := row.Scan(&one); err != nil {
			log.Fatalf("[db] failed to query replica[%d]: %v\n", i, err)
		}
	}
}

func Open() *DB {
	switch connUri.Dialect {
	case DBDialectSQLite:
		database, err := sql.Open(connUri.DriverName, connUri.DSN(dsnModifiers...))
		if err != nil {
			log.Fatalf("[db] failed to open: %v\n", err)
		}
		// Each connection holds its own page cache (see _cache_size), so bound
		// the pool (configurable via max_conns) to keep RSS in check.
		maxConns := connUri.MaxConnection
		if maxConns == 0 {
			maxConns = sqliteDefaultMaxConns
		}
		database.SetMaxOpenConns(maxConns)
		if connUri.MinConnection != 0 {
			// min_conns idle connections stay open for good.
			database.SetMaxIdleConns(connUri.MinConnection)
		} else {
			database.SetMaxIdleConns(maxConns)
			database.SetConnMaxIdleTime(sqliteConnMaxIdleTime)
		}
		db.DB = database
		db.onClose = func() error {
			err := db.DB.Close()
			return err
		}

	case DBDialectPostgres:
		pool, err := pgxpool.New(context.Background(), connUri.DSN())
		if err != nil {
			log.Fatalf("[db] failed to create connection pool: %v\n", err)
		}
		db.DB = stdlib.OpenDBFromPool(pool)
		db.onClose = func() error {
			err := db.DB.Close()
			pool.Close()
			return err
		}
	}

	db.URI = connUri

	for _, replicaUri := range config.DatabaseReplicaURIs {
		if connUri.Dialect != DBDialectPostgres {
			log.Fatalf("[db] replica not supported for %s\n", connUri.Dialect)
		}

		replicaUri, err := ParseConnectionURI(replicaUri)
		if err != nil {
			log.Fatalf("[db] failed to parse replica uri: %v\n", err)
		}
		if replicaUri.Dialect != connUri.Dialect {
			log.Fatalf("[db] replica dialect mismatch: %s\n", replicaUri.Dialect)
		}
		pool, err := pgxpool.New(context.Background(), replicaUri.DSN())
		if err != nil {
			log.Fatalf("[db] failed to create replica connection pool: %v\n", err)
		}
		replica := stdlib.OpenDBFromPool(pool)
		db.replicas = append(db.replicas, replica)
		db.replicaOnClose = append(db.replicaOnClose, func() error {
			err := replica.Close()
			pool.Close()
			return err
		})
	}

	return db
}

func Close() error {
	errs := []error{}
	if db.onClose != nil {
		errs = append(errs, db.onClose())
	}
	for _, onClose := range db.replicaOnClose {
		if onClose != nil {
			errs = append(errs, onClose())
		}
	}
	return errors.Join(errs...)
}
