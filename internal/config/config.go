package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	SpotifyClientID     string
	SpotifyClientSecret string
	DatabasePath        string
	DownloadRoot        string
	PollingInterval     time.Duration
	WorkerCount         int
	Port                string
}

func Load() *Config {
	return &Config{
		SpotifyClientID:     getEnv("SPOTIFY_ID", ""),
		SpotifyClientSecret: getEnv("SPOTIFY_SECRET", ""),
		DatabasePath:        getEnv("DB_PATH", "./storage/spotsync.db"),
		DownloadRoot:        getEnv("DOWNLOAD_ROOT", "./downloads"),
		PollingInterval:     getDurationEnv("POLLING_INTERVAL", 30*time.Minute),
		WorkerCount:         getIntEnv("WORKER_COUNT", 4),
		Port:                getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	valueStr := getEnv(key, "")
	if value, err := time.ParseDuration(valueStr); err == nil {
		return value
	}
	return fallback
}
