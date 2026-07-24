package config

import (
	"encoding/json"
	"log/slog"
	"os"
	"sync"

	"github.com/spf13/viper"
)

type Config struct {
	Prefix                 string `mapstructure:"PREFIX"`
	DiscordToken           string `mapstructure:"DISCORD_TOKEN"`
	OwnerDiscordUserID     string `mapstructure:"OWNER_DISCORD_USER_ID"`
	SayHelloToMasterOnBoot bool   `mapstructure:"SAY_HI_ON_BOOT"`
}

var (
	cfg     *Config
	cfgOnce sync.Once
)

// New init env, this function will load .env file at first if exist it will load environment variable
// APP_ENV is required, if not set, it will panic
// .env file is for local development, environment variable is for production
func New() *Config {
	cfgOnce.Do(func() {
		viper.SetConfigFile(".env")
		err := viper.ReadInConfig()
		if err != nil {
			slog.Warn("Using environment variables")

			viper.AutomaticEnv()
			_ = viper.BindEnv("PREFIX")
			_ = viper.BindEnv("DISCORD_TOKEN")
			_ = viper.BindEnv("OWNER_DISCORD_USER_ID")
			_ = viper.BindEnv("SAY_HI_ON_BOOT")
		}

		err = viper.Unmarshal(&cfg)
		if err != nil {
			slog.Error("Environment can't be loaded", "err", err)
			os.Exit(1)
		}

		if cfg.DiscordToken == "" {
			panic("Discord token is required")
		}

		slog.Info("Settings", slog.Any("config", prettyPrint(cfg)))
	})

	return cfg
}

func GetEnv() *Config {
	return cfg
}

func prettyPrint(i any) string {
	s, _ := json.MarshalIndent(i, "", "\t")
	return string(s)
}
