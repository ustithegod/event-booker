package config

import (
	"time"

	cleanenvport "github.com/wb-go/wbf/config/cleanenv-port"
)

type Config struct {
	DB        DBConfig
	HTTP      HTTPConfig      `yaml:"http" env-required:"true"`
	Logger    LoggerConfig    `yaml:"logger" env-required:"true"`
	Scheduler SchedulerConfig `yaml:"scheduler" env-required:"true"`
	Notifier  NotifierConfig  `yaml:"notifier" env-required:"true"`
	Auth      AuthConfig      `yaml:"auth" env-required:"true"`
}

type DBConfig struct {
	Dsn string `env:"POSTGRES_DSN" env-required:"true"`

	MaxOpenConns    int           `yaml:"max_open_conns" env-default:"25"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env-default:"25"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env-default:"5m"`
}

type LoggerConfig struct {
	Env        string `yaml:"env" env-default:"local"`
	Filename   string `yaml:"filename"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
}

type HTTPConfig struct {
	Address string `yaml:"address" env-default:":8080"`
}

type SchedulerConfig struct {
	ExpireSpec  string `yaml:"expire_spec" env-default:"@every 30s"`
	BatchSize   int    `yaml:"batch_size" env-default:"100"`
	Enabled     bool   `yaml:"enabled" env-default:"true"`
	WithSeconds bool   `yaml:"with_seconds" env-default:"false"`
}

type NotifierConfig struct {
	FromEmail string `yaml:"from_email" env-default:"noreply@event-booker.local"`
}

type AuthConfig struct {
	JWTSecret string        `env:"JWT_SECRET" env-required:"true"`
	JWTTTL    time.Duration `yaml:"jwt_ttl" env-default:"24h"`
}

func MustLoad() *Config {
	var cfg Config
	if err := cleanenvport.Load(&cfg); err != nil {
		panic("failed to read config: " + err.Error())
	}

	return &cfg
}
