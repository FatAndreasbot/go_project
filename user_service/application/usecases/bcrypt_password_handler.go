package usecases

import (
	"golang.org/x/crypto/bcrypt"
)

type BcryptPasswordEncrypter struct{}

const validBcryptHash string = "$2a$12$SByakLXBQUacXeKMXaidL.mjCZVG9KWy0TOMqkClTcOpD70hck80S"

func (enc BcryptPasswordEncrypter) EncryptPassword(password string) (string, error) {
	newPasswordHash, err := bcrypt.GenerateFromPassword([]byte(password), 12) // bcrypt.DefaultCost = 10
	if err != nil {
		return "", err
	}
	return string(newPasswordHash), nil
}

func (enc BcryptPasswordEncrypter) CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func (enc BcryptPasswordEncrypter) FakeCheckPassword(password string) {
	bcrypt.CompareHashAndPassword([]byte(validBcryptHash), []byte(password))
}
