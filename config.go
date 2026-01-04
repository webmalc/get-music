package main

import (
	"github.com/spf13/viper"
)

type config struct {
	outputPath string
	spotdlPath string
	username   string
	password   string
	redisHost  string
	redisDB    int
}

// newConfig creates and initializes a new config.
func newConfig() *config {
	config := &config{}
	config._init()
	config.outputPath = viper.GetString("output_path")
	config.spotdlPath = viper.GetString("spotdl_path")
	config.username = viper.GetString("username")
	config.password = viper.GetString("password")
	config.redisHost = viper.GetString("redis_host")
	config.redisDB = viper.GetInt("redis_db")

	return config
}

// _init initializes the configuration.
func (c *config) _init() {
	viper.Reset()
	viper.SetConfigName(".config")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
}
