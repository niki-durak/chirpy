package auth

import (
	"time"
	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"crypto/rand"
	"encoding/hex"
	"strings"
	"errors"
	"net/http"
)

func HashPassword(password string) (string, error){
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil{
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	check, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil{
		return false, err
	}
	return check, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: "chirpy-access",
		IssuedAt: jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		Subject: userID.String(),
	})
	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(
    tokenString,
    &jwt.RegisteredClaims{},
    func(t *jwt.Token) (interface{}, error) {
        return []byte(tokenSecret), nil
    },
)
	if err != nil{
		return uuid.Nil, err
	}
	subject, err := token.Claims.GetSubject()
	if err != nil{
		return uuid.Nil, err
	}
	id, err := uuid.Parse(subject)
	if err != nil{
		return uuid.Nil, err
	}
	return id, nil
}

func GetBearerToken(headers http.Header) (string, error){
	value := headers.Get("Authorization")
	if value == ""{
		return "", errors.New("no auth header included in request")
	}
	value = strings.TrimPrefix(value, "Bearer ")
	value = strings.TrimSpace(value)
	return value, nil
}

func MakeRefreshToken() string{
	key := make([]byte, 32)
	rand.Read(key)
	str := hex.EncodeToString(key)
	return str
}

func GetAPIKey(headers http.Header) (string, error){
	value := headers.Get("Authorization")
	if value == ""{
		return "", errors.New("no apiKey")
	}
	value = strings.TrimPrefix(value, "ApiKey ")
	value = strings.TrimSpace(value)
	return value, nil
}