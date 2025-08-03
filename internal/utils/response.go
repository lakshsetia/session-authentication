package utils

const (
	MessageRegistrationSuccessfull   = "registration successfull"
	MessageLoginSuccessfull          = "login successfull"
	MessageAuthenticationSuccessfull = "authentication successfull"
	MessageLogoutSuccessfull         = "logout successfull"
)

type UserResponse struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func NewUserResponse(name, email, message string) UserResponse {
	return UserResponse{
		Name:    name,
		Email:   email,
		Message: message,
	}
}