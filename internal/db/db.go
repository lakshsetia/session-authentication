package db

import "github.com/lakshsetia/session-authentication/internal/models"

type DB interface {
	CreateUser(*models.User) (string, error)
}