package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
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
	// 加载.env文件
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables and defaults")
	}

	port, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     port,
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "123456"),
		DBName:     getEnv("DB_NAME", "short_chain"),
		ServerPort: getEnv("SERVER_PORT", ":8899"),
		SecretKey:  getEnv("SECRET_KEY", "your-secret-key-here"),
	}
}

// 可以指定多个可能的.env文件路径
func LoadConfigWithPaths(envPaths ...string) *Config {
	var err error

	if len(envPaths) == 0 {
		// 默认查找顺序
		envPaths = []string{".env", "../.env", "../../.env"}
	}

	// 尝试加载指定路径的.env文件
	for _, path := range envPaths {
		err = godotenv.Load(path)
		if err == nil {
			log.Printf("Successfully loaded environment from: %s", path)
			break
		}
	}

	if err != nil {
		log.Println("Warning: No .env file found in specified paths, using environment variables and defaults")
	}

	port, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     port,
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "root"),
		DBName:     getEnv("DB_NAME", "short_chain"),
		ServerPort: getEnv("SERVER_PORT", ":8899"),
		SecretKey:  getEnv("SECRET_KEY", "your-secret-key-here"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
