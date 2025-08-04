package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/lakshsetia/session-authentication/internal/config"
	"github.com/lakshsetia/session-authentication/internal/models"
	"github.com/lakshsetia/session-authentication/internal/utils"
	"github.com/lib/pq"
)

type Postgres struct {
	db *sql.DB
}

func NewPostgres(config *config.Config) (*Postgres, error) {
	postgres := config.Database.Postgres
	user, passwd, dbname, host, port :=	postgres.User, postgres.Password, postgres.DBName, postgres.Host, postgres.Port
	if user == "" || passwd == "" || dbname == "" || host == "" || port == "" {
		return nil, fmt.Errorf("database connection parameters not specified\nuser=%v password=%v dbname=%v host=%v port=%v", user, passwd, dbname, host, port)
	}
	connectionStr := fmt.Sprintf("user=%v password=%v dbname=%v host=%v port=%v sslmode=disable", user, passwd, dbname, host, port)
	db, err := sql.Open("postgres", connectionStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	_, err = db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)
	if err != nil {
		return nil, fmt.Errorf("failed to create extension: %w", err)
	}
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS users(
	id UUID PRIMARY KEY NOT NULL,
	name VARCHAR(255) NOT NULL,
	email VARCHAR(255) UNIQUE NOT NULL,
	password_hash VARCHAR(255) NOT NULL
	)`)
	if err != nil {
		return nil, fmt.Errorf("failed to create table users: %w", err)
	}
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS sessions(
	session_token UUID PRIMARY KEY NOT NULL,
	csrf_token UUID NOT NULL,
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	expires_at TIMESTAMPTZ NOT NULL
	)`)
	if err != nil {
		return nil, fmt.Errorf("failed to create table sessions: %w", err)
	}
	return &Postgres{
		db: db,
	}, nil
}
func (postgres *Postgres) CreateUser(user *models.User) (string, error) {
	var userId string
	err := postgres.db.QueryRow("INSERT INTO users (id, name, email, password_hash) VALUES (uuid_generate_v4(), $1, $2, $3) RETURNING id", user.Name, user.Email, user.Password).Scan(&userId)
	if err != nil {
		// unique email constraint violation
		if err.(*pq.Error).Code == "23505" {
			return "", fmt.Errorf("an account with same eamil already exists")
		}
		return "", fmt.Errorf("failed to create user: %w", err)
	}
	return userId, nil
}
func (postgres *Postgres) CreateSession(userId string) (string, string, time.Time, error) {
	var sessionToken, csrfToken string
	var expiresAt time.Time
	err := postgres.db.QueryRow("INSERT INTO sessions (session_token, csrf_token, user_id, expires_at) VALUES (uuid_generate_v4(), uuid_generate_v4(), $1, NOW() + INTERVAL '3 MINUTES') RETURNING session_token, csrf_token, expires_at", userId).Scan(&sessionToken, &csrfToken, &expiresAt)
	if err != nil {
		return "", "", time.Now(), fmt.Errorf("failed create session: %w", err)
	}
	return sessionToken, csrfToken, expiresAt, nil
}
func (postgres *Postgres) AuthenticateUser(loginUser *models.Login) (models.User, error) {
	var user models.User
	err := postgres.db.QueryRow("SELECT id, name, email, password_hash FROM users WHERE email=$1", loginUser.Email).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to retrieve user: %w", err)
	}
	if !utils.ComparePasswords(user.Password, loginUser.Password) {
		return models.User{}, fmt.Errorf("authentication failed")
	}
	return user, nil
}
func (postgres *Postgres) AuthenticateSession(sessionToken, csrfToken string) (models.User, error) {
	var actualCsrfToken, userId string
	var expiresAt time.Time
	err := postgres.db.QueryRow("SELECT csrf_token, user_id, expires_at FROM sessions WHERE session_token=$1", sessionToken).Scan(&actualCsrfToken, &userId, &expiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, fmt.Errorf("session-token does not match")
		}
		return models.User{}, err
	}
	if actualCsrfToken != csrfToken {
		return models.User{}, fmt.Errorf("csrf-token does not match")
	}
	if time.Now().After(expiresAt) {
		postgres.DeleteSession(sessionToken)
		return models.User{}, fmt.Errorf("session timeout")
	}
	user, err := postgres.GetUserById(userId)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}
func (postgres *Postgres) DeleteSession(sessionToken string) error {
	_, err := postgres.db.Exec("DELETE FROM sessions WHERE session_token=$1", sessionToken)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}
func (postgres *Postgres) GetUserById(userId string) (models.User, error) {
	var user models.User
	err := postgres.db.QueryRow("SELECT id, name, email, password_hash FROM users WHERE id=$1", userId).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to retrieve user: %w", err)
	}
	return user, nil
}
func (postgres *Postgres) CleanupExpiredSessions() error {
	_, err := postgres.db.Exec("DELETE FROM sessions WHERE NOW() > expired_at")
	if err != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", err)
	}
	return nil
}