package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID        int64     `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	Name      string    `db:"name" json:"name"`
	Role      string    `db:"role" json:"role"`
	Password  string    `db:"password" json:"password"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type UserStore struct {
	Conn *pgx.Conn
}

func NewUserStore(conn *pgx.Conn) *UserStore {
	return &UserStore{Conn: conn}
}

func (s *UserStore) List(ctx context.Context) ([]User, error) {
	rows, err := s.Conn.Query(ctx, "SELECT * FROM users")
	if err != nil {
		return []User{}, err
	}

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[User])
	if err != nil {
		return []User{}, err
	}

	return users, nil
}

func (s *UserStore) Register(ctx context.Context, user *User) error {
	query := `INSERT INTO users(email,name,role,password) VALUES(@email, @name, @role, @password)`

	args := pgx.NamedArgs{
		"email":    user.Email,
		"name":     user.Name,
		"role":     "USER",
		"password": user.Password,
	}

	_, err := s.Conn.Exec(ctx, query, args)
	if err != nil {
		return err
	}

	return nil
}
