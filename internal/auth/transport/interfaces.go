package transport

import (
	"context"

	"github.com/MarioR10/Proyecto-Go/internal/auth/domain"
	"github.com/MarioR10/Proyecto-Go/internal/auth/service"
)

// interfaces que ese paquete consume
type authService interface {
	Register(ctx context.Context, email, password string) (domain.User, error)
	Login(ctx context.Context, email, password string) (service.AuthTokens, error)
}
