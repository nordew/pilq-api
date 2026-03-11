package config

import (
	"fmt"
	"strings"
	"time"

	"pilq/pkg/logger"
)

type Config struct {
	App       string `conf:"default:pilq"`
	Env       string `conf:"default:dev"`
	Log       logger.Config
	DB        DB
	HTTP      HTTP
	Resend    Resend
	RateLimit RateLimit
	CORS      CORS
}

type RateLimit struct {
	Max        int           `conf:"default:20"`
	Expiration time.Duration `conf:"default:1m"`
}

type HTTP struct {
	Host           string `conf:"default:0.0.0.0"`
	Port           int    `conf:"default:3000"`
	BodyLimit      int    `conf:"default:65536"`
	TrustedProxies string
	MetricsToken   string `conf:"mask"`
}

func (h HTTP) Addr() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

func (h HTTP) Proxies() []string {
	if h.TrustedProxies == "" {
		return nil
	}
	return strings.Split(h.TrustedProxies, ",")
}

type CORS struct {
	AllowOrigins string `conf:"default:*"`
	AllowMethods string `conf:"default:GET,POST,OPTIONS"`
	AllowHeaders string `conf:"default:Content-Type"`
	MaxAge       int    `conf:"default:86400"`
}

func (c CORS) Origins() []string {
	if c.AllowOrigins == "" {
		return nil
	}
	return strings.Split(c.AllowOrigins, ",")
}

func (c CORS) Methods() []string {
	if c.AllowMethods == "" {
		return nil
	}
	return strings.Split(c.AllowMethods, ",")
}

func (c CORS) Headers() []string {
	if c.AllowHeaders == "" {
		return nil
	}
	return strings.Split(c.AllowHeaders, ",")
}

func (c Config) IsDev() bool {
	return c.Env == "dev"
}

type Resend struct {
	APIKey      string `conf:"mask"`
	FromAddress string `conf:"default:noreply@pilq.app"`
}

type DB struct {
	Host         string        `conf:"default:localhost"`
	Port         int           `conf:"default:5432"`
	User         string        `conf:"default:postgres"`
	Password     string        `conf:"mask"`
	Name         string        `conf:"default:pilq"`
	SSLMode      string        `conf:"default:disable"`
	MaxOpenConns int           `conf:"default:25"`
	MaxIdleConns int           `conf:"default:25"`
	MaxIdleTime  time.Duration `conf:"default:15m"`
}

func (db DB) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		db.Host, db.Port, db.User, db.Password, db.Name, db.SSLMode,
	)
}
