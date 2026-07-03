package config

import (
	"errors"
	"strings"

	"github.com/spf13/viper"
)

// Config is built once at startup and injected explicitly — there is no global.
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	HIS      HISConfig      `mapstructure:"his"`
}

type HISConfig struct {
	HospitalABaseURL string `mapstructure:"hospital_a_base_url"`
	TimeoutSeconds   int    `mapstructure:"timeout_seconds"`
}

type AppConfig struct {
	Port int    `mapstructure:"port"`
	Env  string `mapstructure:"env"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	SSLMode  string `mapstructure:"sslmode"`
}

type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

// Load reads config.<nothing>.yaml from configPath, applies environment-variable
// overrides (prefix AGNOS_, nested keys joined with _), then validates.
//
// Example: database.password  ->  AGNOS_DATABASE_PASSWORD
func Load(configPath, env string) (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(configPath)

	v.SetEnvPrefix("AGNOS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		// Missing file is fine — defaults + env vars can fully drive config.
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	cfg.App.Env = env

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// setDefaults registers every key so that Unmarshal picks up env overrides
// even when the key is absent from the config file.
func setDefaults(v *viper.Viper) {
	v.SetDefault("app.port", 8010)

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.password", "")
	v.SetDefault("database.name", "agnos")
	v.SetDefault("database.sslmode", "disable")

	v.SetDefault("jwt.secret", "")
	v.SetDefault("jwt.expire_hours", 72)

	v.SetDefault("his.hospital_a_base_url", "https://hospital-a.api.co.th")
	v.SetDefault("his.timeout_seconds", 10)
}

func (c *Config) validate() error {
	if c.Database.Host == "" {
		return errors.New("config: database.host is required")
	}
	if c.Database.Name == "" {
		return errors.New("config: database.name is required")
	}
	if c.App.Port == 0 {
		return errors.New("config: app.port is required")
	}
	return nil
}
