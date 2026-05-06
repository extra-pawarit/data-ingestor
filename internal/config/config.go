package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	GCS struct {
		Bucket     string `mapstructure:"bucket"`
		Prefix     string `mapstructure:"prefix"`
		LocalPath  string `mapstructure:"local_path"`
	} `mapstructure:"gcs"`

	Kvrocks struct {
		Address   string `mapstructure:"address"`
		Password  string `mapstructure:"password"`
		DB        int    `mapstructure:"db"`
		BatchSize int    `mapstructure:"batch_size"`
	} `mapstructure:"kvrocks"`

	Namespace string `mapstructure:"namespace"` // Format: "project:dataset"
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Defaults
	viper.SetDefault("gcs.local_path", "./tmp")
	viper.SetDefault("kvrocks.batch_size", 10000)
	viper.SetDefault("kvrocks.db", 0)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
