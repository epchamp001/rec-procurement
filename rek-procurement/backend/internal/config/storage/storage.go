package storage

import (
	"go.uber.org/zap"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StorageConfig struct {
	Postgres PostgresConfig `mapstructure:"postgres"`
}

func (s *StorageConfig) ConnectMaster(log *zap.SugaredLogger) (*pgxpool.Pool, error) {
	return s.Postgres.connect(s.Postgres.Master, log)
}

func (s *StorageConfig) GetDSN() string {
	return s.Postgres.buildDSN(s.Postgres.Master)
}
