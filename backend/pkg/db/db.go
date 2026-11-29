package db

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"aipath/backend/config"
)

// Open opens a configured pool and initializes GORM without changing the database schema.
func Open(ctx context.Context, database config.Database) (*gorm.DB, *sql.DB, error) {
	pool, err := OpenPool(ctx, database)
	if err != nil {
		return nil, nil, err
	}

	orm, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
		NowFunc:              func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		pool.Close()
		return nil, nil, errors.New("database initialization failed")
	}

	return orm, pool, nil
}

// OpenPool opens PostgreSQL using the configured connection and pool settings.
func OpenPool(ctx context.Context, database config.Database) (*sql.DB, error) {
	connection, err := ConnectionConfig(database)
	if err != nil {
		return nil, err
	}

	pool := stdlib.OpenDB(*connection)
	pool.SetMaxOpenConns(database.Pool.MaxOpen)
	pool.SetMaxIdleConns(database.Pool.MaxIdle)
	pool.SetConnMaxLifetime(database.Pool.MaxLifetime)
	pool.SetConnMaxIdleTime(database.Pool.MaxIdleTime)

	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, errors.New("database connection failed")
	}

	return pool, nil
}

// ConnectionConfig converts discrete settings to a pgx configuration.
func ConnectionConfig(database config.Database) (*pgx.ConnConfig, error) {
	address := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(database.Username, database.Password),
		Host:   net.JoinHostPort(database.Host, strconv.Itoa(int(database.Port))),
		Path:   "/" + database.Name,
	}
	address.RawPath = "/" + url.PathEscape(database.Name)
	address.RawQuery = url.Values{"sslmode": {database.SSLMode}}.Encode()

	connection, err := pgx.ParseConfig(address.String())
	if err != nil {
		return nil, errors.New("invalid PostgreSQL configuration")
	}
	return connection, nil
}
