package postgres

import (
	"LyceumGo/pkg/logger"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxConn         = 10
	defaultMaxConnLifeTime = time.Hour
	defaultMaxConnIdleTime = 30 * time.Minute
	defaultConnectTimeout  = 5 * time.Second
)

type Options struct {
	MaxConn         int32
	MaxConnLifeTime time.Duration
	MaxConnIdleTime time.Duration
	ConnectTimeout  time.Duration
}

func NewPool(ctx context.Context, dsn string, opts ...Options) (*pgxpool.Pool, error) {
	logger := logger.FromLogger(ctx)
	cfg, err := pgxpool.ParseConfig(dsn) // DatabaSeName???
	if err != nil {
		logger.Info("pgxpool connection string is invalid")
		return nil, fmt.Errorf("NewPool(): %w", err)
	}
	opt := defaultOptions()

	if len(opts) > 0 {
		applyOptions(cfg, &opts[0])
	} else {
		applyOptions(cfg, opt)
	}

	connectCtx, cancel := context.WithTimeout(ctx, defaultConnectTimeout)

	defer cancel()

	pool, err := pgxpool.NewWithConfig(connectCtx, cfg)
	if err != nil {
		logger.Info("pgxpool connection string is invalid")
		return nil, fmt.Errorf("NewPool(): %w", err)
	}
	fmt.Println("dsn is" + dsn)
	if err := pool.Ping(connectCtx); err != nil {
		pool.Close()
		logger.Info("pgxpool ping  is invalid")
		return nil, fmt.Errorf("NewPool() - ping connection: %w", err)
	}
	return pool, nil

}

// make a wrapper
func MustNewPool(ctx context.Context, dsn string, opts ...Options) *pgxpool.Pool {
	logger := logger.FromLogger(ctx)

	pool, err := NewPool(ctx, dsn, opts...)

	if err != nil {
		logger.Fatal("Could not create a new pool - MustNewPool()")
		panic(err)
	}
	return pool
}

func defaultOptions() *Options {
	return &Options{
		MaxConn:         defaultMaxConn,
		MaxConnLifeTime: defaultMaxConnLifeTime,
		MaxConnIdleTime: defaultMaxConnIdleTime,
		ConnectTimeout:  defaultConnectTimeout,
	}
}

func applyOptions(cfg *pgxpool.Config, opts *Options) {
	if opts.MaxConn > 0 {
		cfg.MaxConns = opts.MaxConn
	}
	if opts.MaxConnLifeTime > 0 {
		cfg.MaxConnLifetime = opts.MaxConnLifeTime
	}
	if opts.MaxConnIdleTime > 0 {
		cfg.MaxConnIdleTime = opts.MaxConnIdleTime
	}
	if opts.ConnectTimeout > 0 {
		cfg.PingTimeout = opts.ConnectTimeout
	}
}
