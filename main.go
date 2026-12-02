package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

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

	// postgres://username:password@localhost:5432/database_name
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("DB Connect error %v", err)
	}
	defer conn.Close(context.Background())

	type User struct {
		ID        int64     `db:"id"`
		Name      string    `db:"name"`
		Email     string    `db:"email"`
		CreatedAt time.Time `db:"created_at"`
	}

	rows, err := conn.Query(context.Background(), "SELECT * FROM users")
	if err != nil {
		log.Fatalf("Query errorL %v", err)
	}

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[User])
	if err != nil {
		log.Fatalf("Query errorL %v", err)
	}

	fmt.Println(users)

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
