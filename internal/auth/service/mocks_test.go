package service

import (
	"context"
	"time"

	"github.com/MarioR10/Proyecto-Go/internal/auth/domain"
	"github.com/google/uuid"
)

// MOCK FALSO DEL REPOSITORIO
type MockUserRepository struct {
	err          error       //permite simular un fallo del repositorio.
	saved        domain.User //permite inspeccionar qué usuario recibió el repositorio.
	createCalled bool        //permite verificar si el servicio llegó a invocar CreateUser.
	findCalled   bool
	findEmail    string
	foundUser    domain.User
}

type MockTokenIssuer struct {
	called    bool
	token     string
	expDate   time.Time
	issuerErr error
}

func (m *MockUserRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {

	m.createCalled = true
	m.saved = user
	if m.err != nil {
		return domain.User{}, m.err
	}
	return user, nil
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {

	m.findCalled = true
	m.findEmail = email

	if m.err != nil {
		return domain.User{}, m.err
	}
	return m.foundUser, nil

}

func (m *MockTokenIssuer) IssueAccessToken(subject uuid.UUID) (string, time.Time, error) {
	m.called = true
	if m.issuerErr != nil {
		return "", time.Time{}, m.issuerErr
	}

	return m.token, m.expDate, nil
}
