package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/petrovick-dev/dictcore/internal/config"
)

// Pools owns the two independent connection pools for one schema.
type Pools struct {
	master  *sql.DB
	replica *sql.DB
}

// Open checks both endpoints before the service accepts requests.
func Open(ctx context.Context, cfg config.MySQLConfig) (*Pools, error) {
	masterConfig := connectionConfig(cfg.Master, cfg.Database)
	// An unchanged UPDATE must still count the row matching its primary key.
	masterConfig.ClientFoundRows = true
	master, err := openPool(ctx, masterConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to MySQL master: %w", err)
	}
	replica, err := openPool(ctx, connectionConfig(cfg.Replica, cfg.Database))
	if err != nil {
		_ = master.Close()
		return nil, fmt.Errorf("connect to MySQL replica: %w", err)
	}
	return &Pools{master: master, replica: replica}, nil
}

// Close releases both pools, even if one fails to close.
func (p *Pools) Close() error {
	return errors.Join(p.replica.Close(), p.master.Close())
}

func connectionConfig(endpoint config.MySQLEndpoint, database string) *mysql.Config {
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(endpoint.Host, strconv.Itoa(endpoint.Port))
	cfg.User = endpoint.User
	cfg.Passwd = endpoint.Password
	cfg.DBName = database
	cfg.ParseTime = true
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	cfg.WriteTimeout = 5 * time.Second
	return cfg
}

func openPool(ctx context.Context, cfg *mysql.Config) (*sql.DB, error) {
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
