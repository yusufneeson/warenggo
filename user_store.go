package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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

func cryptRand(len int) string {
	key := make([]byte, len)
	rand.Read(key)
	return fmt.Sprintf("%x", key)
}

func sign(msg string, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(msg))
	return mac.Sum(nil)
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

var ErrEmailNotExists = errors.New("email not exists")
var ErrPasswordInvalid = errors.New("password invalid")

func (s *UserStore) Login(ctx context.Context, user *User) (*User, error) {
	rows, err := s.Conn.Query(ctx, `SELECT * FROM users WHERE email=$1`, user.Email)
	if err != nil {
		return nil, fmt.Errorf("login user: %w", err)
	}

	defer rows.Close()

	u, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		return nil, fmt.Errorf("login collect row: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(user.Password)); err != nil {
		return nil, fmt.Errorf("compare hash: %w", ErrPasswordInvalid)
	}

	return &u, nil
}

func (s *UserStore) StoreSession(ctx context.Context, user *User) (string, string, error) {
	token := cryptRand(32)
	secKey := loadConfig().SecKey

	var sessionID int64
	err := s.Conn.QueryRow(ctx, `
		INSERT INTO sessions(user_id, token_hash, expires_at)
		VALUES($1, $2, $3)
		RETURNING id
	`,
		user.ID,
		hex.EncodeToString(sign(token, secKey)),
		time.Now().Add(5*time.Minute),
	).Scan(&sessionID)

	if err != nil {
		return "", "", fmt.Errorf("session insert: %w", err)
	}

	refresh := cryptRand(64)
	_, err = s.Conn.Exec(ctx, `
		INSERT INTO refresh_tokens(session_id, refresh_token_hash, expires_at)
		VALUES($1, $2, $3)
	`,
		sessionID,
		hex.EncodeToString(sign(refresh, loadConfig().SecKey)),
		time.Now().Add(30*time.Hour*24),
	)

	if err != nil {
		return "", "", fmt.Errorf("refresh_tokens insert: %w", err)
	}

	return token, refresh, nil
}

func (s *UserStore) Verify(ctx context.Context, token string) (int64, error) {
	sig := hex.EncodeToString(sign(token, loadConfig().SecKey))

	var uid int64
	if err := s.Conn.QueryRow(ctx, `SELECT user_id FROM sessions WHERE token_hash=$1 AND expires_at > NOW()`, sig).Scan(&uid); err != nil {
		return uid, fmt.Errorf("select sessions: %w", err)
	}

	return uid, nil
}

func (s *UserStore) Profile(ctx context.Context, uid int64) (User, error) {
	rows, err := s.Conn.Query(ctx, `SELECT * FROM users WHERE id=$1`, uid)
	if err != nil {
		return User{}, fmt.Errorf("select user: %w", err)
	}

	u, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		return User{}, fmt.Errorf("collect user: %w", err)
	}

	return u, nil
}
