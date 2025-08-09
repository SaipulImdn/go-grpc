package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	Port int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnvAsInt("GRPC_PORT", 50051),
		},
	}
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
