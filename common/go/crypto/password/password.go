package password

import (
	"crypto/sha256"
	"fmt"

	"golang.org/x/crypto/scrypt"
	"urus.city/common/go/crypto/random"
)

// HashPassword returns password hash by password and salt
func HashPassword(password, salt []byte) (string, error) {
	h := sha256.New()
	dk, err := scrypt.Key(password, salt, 1<<16, 8, 1, 256)
	if err != nil {
		return "", err
	}
	h.Write(dk)
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// EncryptPassword returns hashed password and salt
func EncryptPassword(password string) (string, string, error) {
	salt := random.GenerateString(random.ALL, 32)
	hash, err := HashPassword([]byte(password), []byte(salt))
	if err != nil {
		return "", "", err
	}

	return hash, salt, nil
}
