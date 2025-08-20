package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	ServerPort string
	SecretKey  string
}

func LoadConfig() *Config {
	port, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     port,
		DBUser:     getEnv("DB_USER", "short_chain"),
		DBPassword: getEnv("DB_PASSWORD", "EzsfbhJzxeW2pMHM"),
		DBName:     getEnv("DB_NAME", "short_chain"),
		ServerPort: getEnv("SERVER_PORT", ":8899"),
		SecretKey:  getEnv("SECRET_KEY", "your-secret-key-here"),
	}
}

//func LoadConfig() *Config {
//	port, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))
//
//	return &Config{
//		DBHost:     getEnv("DB_HOST", "localhost"),
//		DBPort:     port,
//		DBUser:     getEnv("DB_USER", "root"),
//		DBPassword: getEnv("DB_PASSWORD", "root"),
//		DBName:     getEnv("DB_NAME", "short_chain"),
//		ServerPort: getEnv("SERVER_PORT", ":8899"),
//		SecretKey:  getEnv("SECRET_KEY", "your-secret-key-here"),
//	}
//}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
