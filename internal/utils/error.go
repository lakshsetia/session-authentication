package utils

const (
	LevelBackend  = "backend"
	LevelDatabase = "database"
)
const (
	MessageUnauthorized       = "unauthorized"
	MessageInvalidMethod      = "invalid method"
	MessageBadRequest         = "bad request"
	MessgaeBadURL             = "bad URL"
	MessageRegistrationFailed = "failed to register user"
)

type ErrorResponse struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

func NewErrorResponse(level, message string) ErrorResponse {
	return ErrorResponse{
		Level:   level,
		Message: message,
	}
}
