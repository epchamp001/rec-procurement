package app

import (
	"fmt"
	"os"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func SetupSugarLogger(cfg config.LoggerConfig) (*zap.SugaredLogger, error) {
	var zapCfg zap.Config
	switch cfg.Mode {
	case "dev", "development":
		zapCfg = zap.NewDevelopmentConfig()
		zapCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	case "prod", "production":
		zapCfg = zap.NewProductionConfig()
		zapCfg.EncoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
	default:
		fmt.Fprintf(os.Stderr, "[logger] warning: unknown mode %q, defaulting to production\n", cfg.Mode)
		zapCfg = zap.NewProductionConfig()
	}

	lvl, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		lvl = zapcore.InfoLevel
	}
	zapCfg.Level = zap.NewAtomicLevelAt(lvl)
	zapCfg.Encoding = cfg.Encoding
	zapCfg.OutputPaths = cfg.OutputPaths
	zapCfg.ErrorOutputPaths = cfg.ErrorOutputPaths
	zapCfg.DisableCaller = cfg.DisableCaller
	zapCfg.DisableStacktrace = cfg.DisableStacktrace
	if cfg.DisableCaller {
		zapCfg.EncoderConfig.CallerKey = ""
	}
	if cfg.Sampling != nil {
		zapCfg.Sampling = &zap.SamplingConfig{
			Initial:    cfg.Sampling.Initial,
			Thereafter: cfg.Sampling.Thereafter,
		}
	}
	ec := &zapCfg.EncoderConfig
	ec.TimeKey = cfg.TimestampKey
	ec.EncodeTime = zapcore.ISO8601TimeEncoder
	if cfg.CapitalizeLevel {
		ec.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}
	if len(cfg.InitialFields) > 0 {
		zapCfg.InitialFields = cfg.InitialFields
	}

	buildOpts := []zap.Option{}
	if !cfg.DisableCaller {
		buildOpts = append(buildOpts, zap.AddCaller(), zap.AddCallerSkip(1))
	}
	if !cfg.DisableStacktrace {
		buildOpts = append(buildOpts, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	baseLogger, err := zapCfg.Build(buildOpts...)
	if err != nil {
		return nil, err
	}
	return baseLogger.Sugar(), nil
}
