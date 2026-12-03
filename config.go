package main

import "os"

type Config struct {
	DBPort string
	DBHost string
	DBUser string
	DBPass string
	DBName string
	SecKey []byte
}

func loadConfig() *Config {
	return &Config{
		DBPort: getEnv("DB_PORT", ""),
		DBHost: getEnv("DB_HOST", ""),
		DBUser: getEnv("DB_USER", ""),
		DBPass: getEnv("DB_PASS", ""),
		DBName: getEnv("DB_NAME", ""),
		SecKey: []byte(getEnv("SECRET_KEY", "")),
	}
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}

	return val
}
