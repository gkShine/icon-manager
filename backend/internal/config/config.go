package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AppEnv  string
	APIAddr string

	DatabaseDSN    string
	DatabaseDriver string
	DBHost         string
	DBPort         int
	DBUser         string
	DBPassword     string
	DBName         string

	JWTSecret     string
	JWTTTLHours   int
	AdminUsername string
	AdminPassword string

	StorageDriver string
	StorageRoot   string

	EngineConcurrency      int
	EnginePollIdleMS       int
	EngineLeaseSeconds     int
	EngineHeartbeatSeconds int
	IconifyCollectionsURL  string
	IconifyJSONBaseURL     string

	MaxUploadBytes   int64
	MaxUploadFiles   int
	MaxZipTotalBytes int64
	MaxZipFiles      int
	MaxJSONBytes     int64
}

// fileConfig mirrors config.yaml; zero values mean "not set in file".
type fileConfig struct {
	App struct {
		Env     string `yaml:"env"`
		APIAddr string `yaml:"api_addr"`
	} `yaml:"app"`
	Database struct {
		DSN      string `yaml:"dsn"`
		Driver   string `yaml:"driver"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	} `yaml:"database"`
	Auth struct {
		JWTSecret     string `yaml:"jwt_secret"`
		JWTTTLHours   int    `yaml:"jwt_ttl_hours"`
		AdminUsername string `yaml:"admin_username"`
		AdminPassword string `yaml:"admin_password"`
	} `yaml:"auth"`
	Storage struct {
		Driver string `yaml:"driver"`
		Root   string `yaml:"root"`
	} `yaml:"storage"`
	Engine struct {
		Concurrency      int `yaml:"concurrency"`
		PollIdleMS       int `yaml:"poll_idle_ms"`
		LeaseSeconds     int `yaml:"lease_seconds"`
		HeartbeatSeconds int `yaml:"heartbeat_seconds"`
	} `yaml:"engine"`
	Iconify struct {
		CollectionsURL string `yaml:"collections_url"`
		JSONBaseURL    string `yaml:"json_base_url"`
	} `yaml:"iconify"`
	Limits struct {
		MaxUploadBytes   int64 `yaml:"max_upload_bytes"`
		MaxUploadFiles   int   `yaml:"max_upload_files"`
		MaxZipTotalBytes int64 `yaml:"max_zip_total_bytes"`
		MaxZipFiles      int   `yaml:"max_zip_files"`
		MaxJSONBytes     int64 `yaml:"max_json_bytes"`
	} `yaml:"limits"`
}

func loadFile() (fileConfig, error) {
	var fc fileConfig
	paths := []string{os.Getenv("CONFIG_FILE"), "configs/config.yaml", "config.yaml", "../configs/config.yaml", "../config.yaml", "../../configs/config.yaml", "../../config.yaml"}
	for _, p := range paths {
		if p == "" {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fc, fmt.Errorf("read config %s: %w", p, err)
		}
		if err := yaml.Unmarshal(data, &fc); err != nil {
			return fc, fmt.Errorf("parse config %s: %w", p, err)
		}
		return fc, nil
	}
	return fc, nil
}

func Load() (*Config, error) {
	fc, err := loadFile()
	if err != nil {
		return nil, err
	}

	c := &Config{
		AppEnv:                 pickStr("APP_ENV", fc.App.Env, "dev"),
		APIAddr:                pickStr("API_ADDR", fc.App.APIAddr, ":8080"),
		DatabaseDSN:            pickStr("DATABASE_DSN", fc.Database.DSN, ""),
		DBHost:                 pickStr("DB_HOST", fc.Database.Host, "127.0.0.1"),
		DBPort:                 pickInt("DB_PORT", fc.Database.Port, 3306),
		DBUser:                 pickStr("DB_USER", fc.Database.User, "icons"),
		DBPassword:             pickStr("DB_PASSWORD", fc.Database.Password, ""),
		DBName:                 pickStr("DB_NAME", fc.Database.Name, "icons"),
		JWTSecret:              pickStr("JWT_SECRET", fc.Auth.JWTSecret, ""),
		JWTTTLHours:            pickInt("JWT_TTL_HOURS", fc.Auth.JWTTTLHours, 12),
		AdminUsername:          pickStr("ADMIN_USERNAME", fc.Auth.AdminUsername, "admin"),
		AdminPassword:          pickStr("ADMIN_PASSWORD", fc.Auth.AdminPassword, ""),
		StorageDriver:          pickStr("STORAGE_DRIVER", fc.Storage.Driver, "local"),
		StorageRoot:            pickStr("STORAGE_ROOT", fc.Storage.Root, "./data"),
		EngineConcurrency:      pickInt("ENGINE_CONCURRENCY", fc.Engine.Concurrency, 2),
		EnginePollIdleMS:       pickInt("ENGINE_POLL_IDLE_MS", fc.Engine.PollIdleMS, 2000),
		EngineLeaseSeconds:     pickInt("ENGINE_LEASE_SECONDS", fc.Engine.LeaseSeconds, 90),
		EngineHeartbeatSeconds: pickInt("ENGINE_HEARTBEAT_SECONDS", fc.Engine.HeartbeatSeconds, 15),
		IconifyCollectionsURL:  pickStr("ICONIFY_COLLECTIONS_URL", fc.Iconify.CollectionsURL, "https://raw.githubusercontent.com/iconify/icon-sets/master/collections.json"),
		IconifyJSONBaseURL:     pickStr("ICONIFY_JSON_BASE_URL", fc.Iconify.JSONBaseURL, "https://raw.githubusercontent.com/iconify/icon-sets/master/json"),
		MaxUploadBytes:         pickInt64("MAX_UPLOAD_BYTES", fc.Limits.MaxUploadBytes, 1048576),
		MaxUploadFiles:         pickInt("MAX_UPLOAD_FILES", fc.Limits.MaxUploadFiles, 100),
		MaxZipTotalBytes:       pickInt64("MAX_ZIP_TOTAL_BYTES", fc.Limits.MaxZipTotalBytes, 52428800),
		MaxZipFiles:            pickInt("MAX_ZIP_FILES", fc.Limits.MaxZipFiles, 2000),
		MaxJSONBytes:           pickInt64("MAX_JSON_BYTES", fc.Limits.MaxJSONBytes, 10485760),
	}

	if c.DatabaseDSN == "" {
		return nil, fmt.Errorf("DATABASE_DSN is required (config.yaml database.dsn or env)")
	}
	c.DatabaseDriver = pickStr("DATABASE_DRIVER", fc.Database.Driver, "")
	if c.DatabaseDriver == "" {
		c.DatabaseDriver = detectDriver(c.DatabaseDSN)
	}
	if c.DatabaseDriver != "mysql" && c.DatabaseDriver != "postgres" {
		return nil, fmt.Errorf("database driver must be mysql or postgres, got %q", c.DatabaseDriver)
	}
	if c.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required (config.yaml auth.jwt_secret or env)")
	}
	if c.AdminPassword == "" {
		return nil, fmt.Errorf("ADMIN_PASSWORD is required (config.yaml auth.admin_password or env)")
	}
	return c, nil
}

// RedactedDSN returns the DSN with the password masked, safe for logs.
func (c *Config) RedactedDSN() string {
	dsn := c.DatabaseDSN
	if c.DatabaseDriver == "postgres" {
		if u, err := url.Parse(dsn); err == nil && u.User != nil {
			if _, hasPw := u.User.Password(); hasPw {
				u.User = url.UserPassword(u.User.Username(), "***")
				return u.String()
			}
		}
		return dsn
	}
	if i := strings.Index(dsn, ":"); i >= 0 {
		if j := strings.Index(dsn[i:], "@"); j >= 0 {
			dsn = dsn[:i+1] + "***" + dsn[i+j:]
		}
	}
	return dsn
}

func detectDriver(dsn string) string {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") || strings.Contains(dsn, "host=") {
		return "postgres"
	}
	return "mysql"
}

func pickStr(key, fileVal, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if fileVal != "" {
		return fileVal
	}
	return def
}

func pickInt(key string, fileVal, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	if fileVal != 0 {
		return fileVal
	}
	return def
}

func pickInt64(key string, fileVal, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	if fileVal != 0 {
		return fileVal
	}
	return def
}
