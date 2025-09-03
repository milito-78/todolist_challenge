package connections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/milito-78/todolist_challenge/configs"
	"github.com/milito-78/todolist_challenge/pkg"
)

func NewPostgresConnection(ctx context.Context, cfg configs.PostgresConfig) (db *sql.DB, err error) {
	var (
		logger    = pkg.GetLoggerFromContext(ctx).With("scope", "func@NewPostgresConnection")
		cancel    context.CancelFunc
		currentDB string
	)

	logger.Info("Creating dsn for postgres connection")

	// postgres DSN format: postgres://user:password@host:port/dbname?sslmode=disable
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name,
	)

	logger.DebugContext(ctx, "Open Postgres connection with credentials", "dsn", dsn)
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		logger.Error("Error during connect to postgres", "error", err)
		return nil, err
	}

	ctx, cancel = context.WithTimeout(ctx, time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		logger.Error("Error during ping postgres!", "error", err)
		return nil, err
	}

	err = db.QueryRowContext(ctx, `SELECT current_database()`).Scan(&currentDB)
	if err != nil || currentDB == "" {
		logger.Error("No database selected or error checking database", "error", err)
		return nil, errors.New("no database selected")
	}

	db.SetConnMaxLifetime(cfg.MaxLifeTimeMinute)
	db.SetConnMaxIdleTime(cfg.MaxIdleTimeMinute)
	db.SetMaxOpenConns(cfg.MaxOpenConnectionCount)
	db.SetMaxIdleConns(cfg.MaxIdleConnectionCount)

	logger.Info("Connected to Postgres")

	return db, nil
}

func ClosePostgresConnection(ctx context.Context, client *sql.DB) error {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "func@ClosePostgresConnection")
	logger.Info("Shutting down Postgres")

	err := client.Close()
	if err != nil {
		logger.Error("Error during access to sqlDB", "error", err)
		return err
	}
	logger.Info("Shutdown successfully Postgres")

	return nil
}
