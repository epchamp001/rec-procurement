package config

type JWTConfig struct {
	AccessSecret string `mapstructure:"access_secret"`
	AccessExpSec int    `mapstructure:"access_exp_sec"`
}

type AuthConfig struct {
	BcryptCost     int          `mapstructure:"bcrypt_cost"`
	PasswordPepper string       `mapstructure:"password_pepper"`
	JWT            JWTConfig    `mapstructure:"jwt"`
	Lockout        LockoutConfig `mapstructure:"lockout"`
}

type LockoutConfig struct {
	MaxAttempts     int `mapstructure:"max_attempts"`      // 5
	LockDurationMin int `mapstructure:"lock_duration_min"` // 15
}
