package models

import "fmt"

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
func (user *User) Validate() error {
	if user.Name == "" {
		return fmt.Errorf("missing field: name")
	}
	if user.Email == "" {
		return fmt.Errorf("missing field: email")
	}
	if len(user.Password) < 8 {
		return fmt.Errorf("invalid field: password")
	}
	return nil
}

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
func (loginInfo *Login) Validate() error {
	if loginInfo.Email == "" {
		return fmt.Errorf("missing field: email")
	}
	if len(loginInfo.Password) < 8 {
		return fmt.Errorf("invalid field: password")
	}
	return nil
}