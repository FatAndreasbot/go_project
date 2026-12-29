package outbound

import (
	"context"
	"spot_instrument_service/domain/models"
)

type UserServicePort interface {
	GetUserPermissions(ctx context.Context) ([]*models.Permission, error)

	CreatePermission()
}
