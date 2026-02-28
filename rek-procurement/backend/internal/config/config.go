package config

import (
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config/storage"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

type Config struct {
	Logging    LoggerConfig       `mapstructure:"logging"`
	GRPCServer GRPCServerConfig   `mapstructure:"grpc_server"`
	Gateway    GatewayConfig      `mapstructure:"gateway"`
	Storage    storage.StorageConfig `mapstructure:"storage"`
	Auth       AuthConfig         `mapstructure:"auth"`
}

func LoadConfig(configPath, envPath string) (*Config, error) {
	_ = godotenv.Load(envPath)

	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	bindEnv := func(key, env string) {
		_ = v.BindEnv(key, env)
	}
	bindEnv("storage.postgres.master.host", "PG_HOST")
	bindEnv("storage.postgres.master.port", "PG_PORT")
	bindEnv("storage.postgres.database", "PG_DATABASE")
	bindEnv("storage.postgres.username", "PG_USER")
	bindEnv("storage.postgres.password", "PG_PASSWORD")
	bindEnv("auth.jwt.access_secret", "JWT_ACCESS_SECRET")
	bindEnv("auth.password_pepper", "PASSWORD_PEPPER")

	if ext := filepath.Ext(configPath); ext == ".yaml" || ext == ".yml" {
		v.SetConfigFile(configPath)
	} else {
		v.AddConfigPath(configPath)
		v.SetConfigName("config")
		v.SetConfigType("yaml")
	}
	if err := v.ReadInConfig(); err != nil {
		return nil, errs.Wrap(err, errs.CodeConfigError, "cannot read config file", "path", configPath)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, errs.Wrap(err, errs.CodeInvalidConfiguration, "cannot unmarshal config into struct")
	}
	return &cfg, nil
}
