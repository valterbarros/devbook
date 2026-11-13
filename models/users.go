package models

import (
	"errors"
	"strings"
	"time"
)

type User struct {
	ID        int       `json:"id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Email     string    `json:"email,omitempty"`
	Nick      string    `json:"nick,omitempty"`
	Password  string    `json:"password,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}

func (u *User) Prepare(step string) error {
	if err := u.valid(step); err != nil {
		return err
	}

	u.format()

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

	if step == "newUser" && u.Password == "" {
		return errors.New("The password is required and can't be blank")
	}

	return nil
}

func (u *User) format() {
	u.Name = strings.TrimSpace(u.Name)
	u.Nick = strings.TrimSpace(u.Nick)
	u.Email = strings.TrimSpace(u.Email)
}
