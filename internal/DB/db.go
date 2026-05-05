package DB

import "golang.org/x/crypto/bcrypt"

type User struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Password  string `json:"password"`
}

func (u *User) GenerateHash() error {
	passwordByte, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	} else {
		u.Password = string(passwordByte)
		return nil
	}
}

var Users []User
