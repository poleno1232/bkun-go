package db

import (
	"App/internal/config"
	"context"
	"database/sql"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type txKey struct{}

type Manager struct {
	db *gorm.DB
}

func InitializeDB(cfg *config.DBConfig) (*Manager, error) {
	database, err := gorm.Open(postgres.Open(cfg.ConnectionString()), &gorm.Config{
		Logger:      logger.Default.LogMode(logger.Info),
		PrepareStmt: true,
	})
	if err != nil {
		return nil, err
	}

	conn, _ := database.DB()
	conn.SetMaxIdleConns(cfg.MaxIdleConns)
	conn.SetMaxOpenConns(cfg.MaxOpenConns)
	conn.SetConnMaxLifetime(cfg.ConnLifetime)

	manager := &Manager{
		db: database,
	}

	fmt.Println("[DATABASE] [INFO] Database connection initialized")

	return manager, nil
}

func (m *Manager) DB(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok && tx != nil {
		return tx.WithContext(ctx)
	}

	return m.db.WithContext(ctx)
}

func (m *Manager) Transaction(ctx context.Context, fn func(txCtx context.Context) error, opts ...*sql.TxOptions) error {
	return m.DB(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey{}, tx)
		return fn(txCtx)
	}, opts...)
}
