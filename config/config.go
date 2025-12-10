package config

import "os"

const (
	defaultHTTPPort = "8080"
	defaultFilePath = "data/data.json"
)

type Config struct {
	ServerPort string
	FilePath   string
}

func InitConfig() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", defaultHTTPPort),
		FilePath:   getEnv("FILE_PATH", defaultFilePath),
	}
}

func getEnv(key, defaultValue string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultValue
}
