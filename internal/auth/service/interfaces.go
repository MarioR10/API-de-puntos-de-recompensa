package service

import (
	"time"

	"github.com/google/uuid"
)

//interfaces que ese paquete consume

type TokenIssuer interface {
	IssueAccessToken(subject uuid.UUID) (string, time.Time, error)
}
