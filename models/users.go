package models

import (
	"errors"
	"example/devbook/internal/security"
	"strings"
	"time"

	"github.com/badoux/checkmail"
)

type User struct {
	ID        int       `json:"id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Email     string    `json:"email,omitempty"`
	Nick      string    `json:"nick,omitempty"`
	Password  string    `json:"password,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	Followers []User    `json:"followers"`
	Following []User    `json:"following"`
	Posts     []Post    `json:"posts"`
}

func (u *User) Prepare(step string) error {
	if err := u.valid(step); err != nil {
		return err
	}

	if err := u.format(step); err != nil {
		return err
	}

	return nil
}

func (u *User) valid(step string) error {
	if u.Name == "" {
		return errors.New("The name is required and can't be blank")
	}

	if u.Nick == "" {
		return errors.New("The nick is required and can't be blank")
	}

	if u.Email == "" {
		return errors.New("The email is required and can't be blank")
	}

	if err := checkmail.ValidateFormat(u.Email); err != nil {
		return errors.New("The email is invalid")
	}

	if step == "newUser" && u.Password == "" {
		return errors.New("The password is required and can't be blank")
	}

	return nil
}

func (u *User) format(step string) error {
	u.Name = strings.TrimSpace(u.Name)
	u.Nick = strings.TrimSpace(u.Nick)
	u.Email = strings.TrimSpace(u.Email)

	if step == "newUser" {
		passWithHash, err := security.Hash(u.Password)
		if err != nil {
			return err
		}

		u.Password = string(passWithHash)
	}

	return nil
}
