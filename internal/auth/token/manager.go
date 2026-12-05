package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Manager struct {
	secret        []byte
	tokenDuration time.Duration
	iss           string
}

func NewManager(secret []byte, tokenDuration time.Duration, iss string) *Manager {
	return &Manager{secret: secret, tokenDuration: tokenDuration, iss: iss}
}

func (m *Manager) IssueAccessToken(subject uuid.UUID) (string, time.Time, error) {

	//Tramo 1. Configuracion de parametros importantes
	issuedAt := time.Now().UTC()               //Fecha actual en formato UTC
	expiresAt := issuedAt.Add(m.tokenDuration) //Le sumamos el TTL programado a la fecha actual
	jti := uuid.NewString()

	//Tramo 2. Claims
	claims := jwt.RegisteredClaims{
		Issuer:    m.iss,
		Subject:   subject.String(),
		ID:        jti,
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	//Empezamos a construir el token pero aun no lo firma ni lo convierte a string, es una preparacion, nos devuelve un *jwt.Token
	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	//Producimos realmente el JWT final: firmamos y parseamos a string, es el JWT con su estructura compacta: headers,payload y firma
	signedToken, err := unsignedToken.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("al firmar el token: %w", err)
	}
	return signedToken, expiresAt, nil

}
