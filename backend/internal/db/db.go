package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/icon-manager/backend/internal/config"
	"github.com/icon-manager/backend/internal/model"
)

// Connect ensures the target database exists (best effort), opens GORM with
// retry, and runs AutoMigrate for all models.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	ensureDatabase(cfg)

	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		NowFunc: func() time.Time { return time.Now().UTC() },
	}

	var gdb *gorm.DB
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		gdb, err = gorm.Open(mysql.Open(cfg.DatabaseDSN), gormCfg)
		if err == nil {
			var sqlDB *sql.DB
			sqlDB, err = gdb.DB()
			if err == nil {
				sqlDB.SetMaxOpenConns(20)
				sqlDB.SetMaxIdleConns(5)
				sqlDB.SetConnMaxLifetime(30 * time.Minute)
				if pingErr := sqlDB.Ping(); pingErr == nil {
					break
				} else {
					err = pingErr
				}
			}
		}
		slog.Warn("database connect retry", "attempt", attempt, "error", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	if err := AutoMigrate(gdb); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	return gdb, nil
}

func ensureDatabase(cfg *config.Config) {
	parsed, err := mysqldriver.ParseDSN(cfg.DatabaseDSN)
	if err != nil {
		slog.Warn("parse DSN for bootstrap failed", "error", err)
		return
	}
	dbName := parsed.DBName
	if !validIdentifier(dbName) {
		slog.Warn("invalid database name in DSN, skip bootstrap", "db", dbName)
		return
	}
	parsed.DBName = ""
	serverDSN := parsed.FormatDSN()
	conn, err := sql.Open("mysql", serverDSN)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetConnMaxLifetime(time.Minute)
	if err := conn.Ping(); err != nil {
		slog.Warn("bootstrap ping failed", "error", err)
		return
	}
	_, err = conn.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
	if err != nil {
		// The configured user may lack CREATE DATABASE privilege; the target
		// database often already exists. Proceed and let Connect surface any
		// real access problem.
		slog.Warn("CREATE DATABASE skipped (will use existing database)", "db", dbName, "error", err)
	}
}

var identifierRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func validIdentifier(s string) bool { return identifierRe.MatchString(s) }

func AutoMigrate(gdb *gorm.DB) error {
	return gdb.AutoMigrate(
		&model.AppUser{},
		&model.AppRole{},
		&model.AppPermission{},
		&model.AppRolePermission{},
		&model.IconLibrary{},
		&model.IconItem{},
		&model.IconSource{},
		&model.IconCategory{},
		&model.IconCategoryRelation{},
		&model.IconTag{},
		&model.IconTagRelation{},
		&model.IconFavorite{},
		&model.IconRecent{},
		&model.IconExport{},
		&model.IconImport{},
		&model.IconCollection{},
		&model.IconSyncTask{},
		&model.EngineTask{},
		&model.IconVersion{},
		&model.IconOperationLog{},
	)
}