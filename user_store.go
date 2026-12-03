package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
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

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(hash), err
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

var ErrEmailExists = errors.New("email already exists")

func (s *UserStore) Register(ctx context.Context, user *User) error {
	hash, err := hashPassword(user.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = s.Conn.Exec(ctx, `INSERT INTO users(email,name,role,password) VALUES(@email, @name, @role, @password)`,
		pgx.NamedArgs{
			"email":    user.Email,
			"name":     user.Name,
			"role":     "USER",
			"password": hash,
		})
	if err != nil {
		var pgerr *pgconn.PgError

		if errors.As(err, &pgerr) && pgerr.Code == "23505" {
			return fmt.Errorf("unique constraint: %w", ErrEmailExists)
		}

		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}
