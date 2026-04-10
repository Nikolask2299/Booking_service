package jwtgen

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtAPI struct {
	secret []byte
}

func NewJwtAPI(secret []byte) *JwtAPI {
	return &JwtAPI{
		secret: secret,
	}
}

func (j *JwtAPI) NewTempTocken(uuid string, role string, duration time.Duration) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.MapClaims{
        "iat": time.Now().Unix(),
        "exp": time.Now().Add(duration).Unix(),
        "uuid": uuid,
        "role": role,
    })
	
	jwtString, err := token.SignedString(j.secret)
	if err != nil {
		return "", err
	}

	return jwtString, nil
}

func (j *JwtAPI) ParseTocken(tockenString string) (map[string]interface{}, error) {
	tockenString = strings.TrimSpace(tockenString)
	tockenString = strings.Trim(tockenString, `"`)

	tockenParse, err := jwt.Parse(tockenString, j.KeyFunction)
	if err != nil {
		return nil, err
	}

	if !tockenParse.Valid {
		switch {
		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, fmt.Errorf("malformed token")
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, fmt.Errorf("invalid signature")
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, fmt.Errorf("token expired")
		default:
			 return nil, fmt.Errorf("invalid token")
		}
    }

	claims, ok := tockenParse.Claims.(jwt.MapClaims)
	if !ok {
        return nil, fmt.Errorf("invalid claims")
    }

	return claims, nil
}

func (j *JwtAPI) KeyFunction(token *jwt.Token) (interface{}, error) {
	
	if _, ok := token.Method.(*jwt.SigningMethodHMAC);!ok {
        return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
    }

	return j.secret, nil
}

