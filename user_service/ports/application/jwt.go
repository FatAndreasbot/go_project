package application

import (
	"context"
	"time"

	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/google/uuid"
)

type JWTUsecasePort interface {
	EncodeAccessJWT(ctx context.Context, sessionID uuid.UUID, subData *models.JWTSubjectData) (string, time.Time, error)
	EncodeRefreshJWT(ctx context.Context, sessionID uuid.UUID) (string, time.Time, error)
	DecodeJWT(ctx context.Context, signedToken string) (uuid.UUID, error)
	DecodeAccessJWT(ctx context.Context, signedToken string) (uuid.UUID, *models.JWTSubjectData, error)
}
