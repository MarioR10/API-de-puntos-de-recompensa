package transport

import (
	"context"

	"github.com/MarioR10/Proyecto-Go/internal/auth/domain"
)

// interfaces que ese paquete consume
type authService interface {
	Register(ctx context.Context, email, password string) (domain.User, error)
	Login(ctx context.Context, email, password string) error
}
