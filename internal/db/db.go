package db

import (
	"time"

	"github.com/lakshsetia/session-authentication/internal/models"
)

type DB interface {
	CreateUser(*models.User) (string, error)
	CreateSession(string) (string, string, time.Time, error)
	AuthenticateUser(*models.Login) (models.User, error)
	AuthenticateSession(string, string) (models.User, error)
	DeleteSession(string) error
	GetUserById(string) (models.User, error)
	CleanupExpiredSessions() error
}