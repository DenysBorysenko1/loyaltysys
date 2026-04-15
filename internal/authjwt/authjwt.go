package authjwt

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"gophermart/internal/config"

	"github.com/golang-jwt/jwt/v4"
)

type Claims struct {
	jwt.RegisteredClaims
	UserID string `json:"uid"`
}

func BuildJWTString(userID string) (string, error) {
	expiration := time.Duration(config.Cfg.JWTExpiration) * time.Second
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
		},
		UserID: userID,
	})

	return token.SignedString([]byte(config.Cfg.JWTSecret))
}

func ParseUserID(tokenString string) (string, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(config.Cfg.JWTSecret), nil
		})
	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", errors.New("token invalid")
	}

	return claims.UserID, nil
}

func SetAuthCookie(w http.ResponseWriter, token string) {
	cookie := &http.Cookie{
		Name:  "token",
		Value: token,
		Path:  "/",
	}
	http.SetCookie(w, cookie)
}
