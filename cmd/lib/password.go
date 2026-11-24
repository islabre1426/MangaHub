package lib

import "golang.org/x/crypto/bcrypt"

func HashPassword(rawPassword string) (string, error) {
	result, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)

	return string(result), err
}

func VerifyPassword(password string, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

	return err == nil
}
