package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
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

func connectDB() (*sql.DB, error) {
	cfg := loadConfig()
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

	db, err := sql.Open("postgres", dsn)

	return db, err
}

func main() {
	_ = godotenv.Load()

	db, err := connectDB()
	if err != nil {
		log.Fatalf("DB Connection error: %v", err)
	}

	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("DB Connection error: %v", err)
	}

	fmt.Println("Success connected")

	// userStore := NewUserStore()
	// userHandler := NewUserHandler(userStore)
	//
	// mux := http.NewServeMux()
	// registerRoutes(mux, userHandler)
	//
	//	if err := http.ListenAndServe(":8000", mux); err != nil {
	//		log.Fatal(err)
	//	}
}
