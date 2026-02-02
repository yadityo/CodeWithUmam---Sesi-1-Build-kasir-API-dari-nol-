package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func InitConfig() {
	// Load .env jika ada
	_ = godotenv.Load()

	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		log.Println("No .env file found, using environment variables only")
	}
}
