package auth

import (
	"errors"
	"example/devbook/internal/config"
	"example/devbook/internal/cookies"
	"fmt"
	"net/http"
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

	if _, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return nil
	}

	return errors.New("token is invalid")
}

func extractToken(r *http.Request) string {
	cookie, err := cookies.Read(r)

	if err != nil {
		return ""
	}

	return cookie["token"]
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
