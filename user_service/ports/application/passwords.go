package application

type PasswordEncrypter interface {
	EncryptPassword(string) (string, error)
	CheckPassword(password, hash string) error
	FakeCheckPassword(string)
}
