package utils

import (
	"golang.org/x/crypto/bcrypt"
)

func GenerateHashPassword(pass string) (string, error) {
	byte, err := bcrypt.GenerateFromPassword([]byte(pass), 14)
	return string(byte), err
}

func CheckPassword(pass, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass))
	return err == nil
}