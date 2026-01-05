package main

import (
	"github.com/spf13/viper"
)

type config struct {
	outputPath      string
	collectionsPath string
	spotdlPath      string
	username        string
	password        string
	redisHost       string
	redisDB         int
	port            string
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
	config.port = viper.GetString("port")
	config.collectionsPath = viper.GetString("collections_path")

	return config
}

// _init initializes the configuration.
func (c *config) _init() {
	viper.Reset()
	viper.SetConfigName(".config")
	viper.AddConfigPath(".")
	viper.SetDefault("port", "8010")

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
}
