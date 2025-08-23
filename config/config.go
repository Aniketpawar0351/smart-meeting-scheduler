package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/joho/godotenv"
)

// Initialize loggers
func init() {
	// Load environment variables from .env file
	envPath, err := GetEnvFilePath()
	if err != nil {
		log.Fatalf("Error getting .env file path: %v", err)
	}

	err = godotenv.Load(envPath)
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}

// Config represents the application configuration

type LogsCfg struct {
	Name  string
	Level string
}

type DBCfg struct {
	Username string
	Password string
	Host     string
	Port     string
	Name     string
	SSLMode  string
	Test     string
}

type Config struct {
	SecretKey string
	AppEnv    string
	AppDebug  string
	Port      string // New field for server port
	URL       string

	Logs *LogsCfg
	DB   *DBCfg
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		AppEnv:    os.Getenv("APP_ENV"),
		AppDebug:  os.Getenv("APP_DEBUG"),
		SecretKey: os.Getenv("SECRET_KEY"),
		Port:      os.Getenv("SERVER_PORT"),
		URL:       os.Getenv("SERVER_URL"),
		Logs: &LogsCfg{
			Name:  os.Getenv("LOG_NAME"),
			Level: os.Getenv("LOG_LEVEL"),
		},
		DB: &DBCfg{
			Username: os.Getenv("DB_USERNAME"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			Name:     os.Getenv("DB_NAME"),
			SSLMode:  os.Getenv("DB_SSLMODE"),
			Test:     os.Getenv("DB_TEST"),
		},
	}

	// Set default server port if not provided
	if cfg.Port == "" {
		cfg.Port = "3000"
	}

	return cfg, nil
}

func GetEnvFilePath() (string, error) {
	// Get the path to the file where this code is written
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("unable to get the current file path")
	}

	// Get the root directory of the project
	projectRoot := findProjectRoot(filename)

	// Construct the path to the .env file
	envPath := filepath.Join(projectRoot, ".env")

	// Check if the file exists
	_, err := os.Stat(envPath)
	if os.IsNotExist(err) {
		return "", fmt.Errorf(".env file does not exist at: %s", envPath)
	}

	return envPath, nil
}

func findProjectRoot(currentPath string) string {
	// Keep going up in the directory structure until we find a go.mod file
	for {
		if _, err := os.Stat(filepath.Join(currentPath, "go.mod")); err == nil {
			return currentPath
		}

		parent := filepath.Dir(currentPath)
		if parent == currentPath {
			// We've reached the root of the file system without finding go.mod
			return ""
		}
		currentPath = parent
	}
}
