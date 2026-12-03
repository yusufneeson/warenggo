package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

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

	authMiddleware := NewAuthMiddleware(userStore)

	mux := http.NewServeMux()
	registerRoutes(mux, userHandler, authMiddleware)
	//
	if err := http.ListenAndServe(":8000", mux); err != nil {
		log.Fatal(err)
	}
}
