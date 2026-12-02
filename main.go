package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type Config struct {
	DBPort string
	DBHost string
	DBUser string
	DBPass string
	DBName string
}

func loadConfig() Config {
	return Config{
		DBPort: getEnv("DB_PORT", ""),
		DBHost: getEnv("DB_HOST", ""),
		DBUser: getEnv("DB_USER", ""),
		DBPass: getEnv("DB_PASS", ""),
		DBName: getEnv("DB_NAME", ""),
	}
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}

	return val
}

func main() {
	_ = godotenv.Load()

	cfg := loadConfig()

	ctx := context.Background()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("DB Connect error %v", err)
	}
	defer conn.Close(ctx)

	userStore := NewUserStore(conn)
	userHandler := NewUserHandler(userStore)
	//
	mux := http.NewServeMux()
	registerRoutes(mux, userHandler)
	//
	if err := http.ListenAndServe(":8000", mux); err != nil {
		log.Fatal(err)
	}
}
