package utils

import "golang.org/x/crypto/bcrypt"

func GeneratePasswordHash(password string) (string, error) {
	hash_password, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(hash_password), nil
}

func ComparePasswords(passwordHash, userPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(userPassword))
	return err == nil
}