package transport

import (
	"context"

	"github.com/MarioR10/Proyecto-Go/internal/auth/domain"
	"github.com/MarioR10/Proyecto-Go/internal/auth/service"
)

type MockUserService struct {
	err            error
	user           domain.User
	calledRegister bool
	calledLogin    bool
	email          string
	password       string
	authTokens     service.AuthTokens
}

func (m *MockUserService) Register(ctx context.Context, email, password string) (domain.User, error) {

	m.calledRegister = true
	if m.err != nil {
		return domain.User{}, m.err
	}
	return m.user, nil
}

func (m *MockUserService) Login(ctx context.Context, email, password string) (service.AuthTokens, error) {

	m.calledLogin = true
	m.email = email
	m.password = password

	if m.err != nil {
		return service.AuthTokens{}, m.err
	}
	return m.authTokens, nil
}
