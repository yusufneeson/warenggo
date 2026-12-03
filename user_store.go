package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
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

var ErrEmailExists = errors.New("Email alredy exists")

func (s *UserStore) Register(ctx context.Context, user *User) error {
	var chk bool
	_ = s.Conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, user.Email).Scan(&chk)

	if chk {
		return ErrEmailExists
	}

	hash, err := hashPassword(user.Password)
	if err != nil {
		return err
	}

	args := pgx.NamedArgs{
		"email":    user.Email,
		"name":     user.Name,
		"role":     "USER",
		"password": hash,
	}

	_, err = s.Conn.Exec(ctx, `INSERT INTO users(email,name,role,password) VALUES(@email, @name, @role, @password)`, args)
	if err != nil {
		return err
	}

	return nil
}
