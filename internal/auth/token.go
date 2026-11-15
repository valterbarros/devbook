package auth

import (
	"errors"
	"example/devbook/internal/config"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
)

func CreateToken(userId int) (string, error) {
	permissions := jwt.MapClaims{}
	permissions["authorized"] = true
	permissions["exp"] = time.Now().Add(time.Hour * 6).Unix()
	permissions["userId"] = userId

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, permissions)

	return token.SignedString(config.SecretKey)
}

func ValidateToken(r *http.Request) error {
	tk := extractToken(r)

	token, err := jwt.Parse(tk, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("method sign unexpected! %v", t.Header["alg"])
		}
		return config.SecretKey, nil
	})

	if err != nil {
		return err
	}

	var test any
	test = ""
	_, ok := test.(string)
	fmt.Println("ok", ok)

	if _, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return nil
	}

	return errors.New("token is invalid")
}

func extractToken(r *http.Request) string {
	token := r.Header.Get("Authorization")

	if len(strings.Split(token, " ")) == 2 {
		return strings.Split(token, " ")[1]
	}

	return ""
}

func ExtractUserId(r *http.Request) (int, error) {
	tk := extractToken(r)

	token, err := jwt.Parse(tk, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("method sign unexpected! %v", t.Header["alg"])
		}
		return config.SecretKey, nil
	})

	if err != nil {
		return 0, err
	}

	if permissions, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// fmt.Println("permissions: ", strconv.pars permissions["userId"].(float64))
		userId, ok := permissions["userId"].(float64)

		if ok {
			return int(userId), nil
		}

		return 0, errors.New("internal error converting")
	}

	return 0, errors.New("Token invalid")
}
