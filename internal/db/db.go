package db

import (
	"time"

	"github.com/lakshsetia/session-authentication/internal/models"
)

type DB interface {
	CreateUser(*models.User) (string, error)
	CreateSession(int) (string, string, time.Time, error)
}