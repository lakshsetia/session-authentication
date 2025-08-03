package postgres

import (
	"database/sql"
	"fmt"

	"github.com/lakshsetia/session-authentication/internal/config"
	"github.com/lakshsetia/session-authentication/internal/models"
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
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE
	created_at TIMESTAMPZ NOT NULL DEFAULT NOW(),
	expires_at TIMESTAMPZ NOT NULL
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
		return "", fmt.Errorf("failed to register user: %w", err)
	}
	return userId, nil
}