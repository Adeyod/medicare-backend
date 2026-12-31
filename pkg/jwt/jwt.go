package jwt

import (
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type JwtService struct {
	secret []byte
}

func NewJwtService(secret string) *JwtService {
	return &JwtService{
		secret: []byte(secret),
	}
}

func (service *JwtService) Sign(
	payload map[string]any,
	expiresIn time.Duration,
) (string, error) {
	now := time.Now().UTC()

	claims := jwtlib.MapClaims{
		"iat": now.Unix(),
		"exp": now.Add(expiresIn).Unix(),
	}

	for key, value := range payload {
		claims[key] = value
	}

	token := jwtlib.NewWithClaims(
		jwtlib.SigningMethodHS256,
		claims,
	)

	return token.SignedString(service.secret)
}

func (service *JwtService) Verify(
	tokenString string,
) (jwtlib.MapClaims, error) {
	token, err := jwtlib.ParseWithClaims(
		tokenString,
		jwtlib.MapClaims{},
		func(token *jwtlib.Token) (any, error) {
			if token.Method != jwtlib.SigningMethodHS256 {
				return nil, fmt.Errorf(
					"unexpected signing method: %v",
					token.Header["alg"],
				)
			}

			return service.secret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid JWT")
	}

	claims, ok := token.Claims.(jwtlib.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid JWT claims")
	}

	return claims, nil
}

func (service *JwtService) GetExpiration(
	tokenString string,
) (time.Time, error) {
	claims, err := service.Verify(tokenString)

	if err != nil {
		return time.Time{}, err
	}

	exp, ok := claims["exp"].(float64)

	if !ok {
		return time.Time{}, fmt.Errorf("invalid JWT expiration")
	}

	return time.Unix(int64(exp), 0).UTC(), nil
}
