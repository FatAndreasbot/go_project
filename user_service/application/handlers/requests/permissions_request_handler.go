package requests

import (
	"context"

	domainerrors "github.com/FatAndreasbot/go_project/user_service/domain/errors"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/google/uuid"
)

type PermissionsRequestHandlerImpl struct {
}

func (h *PermissionsRequestHandlerImpl) GetPermissions(ctx context.Context, cursor *models.Cursor, count int) ([]*models.Permission, models.Cursor, error) {
	// TODO implement

	return nil, models.Cursor{}, domainerrors.NotImplemented
}

func (h *PermissionsRequestHandlerImpl) GetPermission(ctx context.Context, permissionID uuid.UUID) (*models.Permission, error) {
	// TODO implement

	return nil, domainerrors.NotImplemented
}

func (h *PermissionsRequestHandlerImpl) CreatePermission(ctx context.Context, permissionName string) (*models.Permission, error) {
	// TODO implement

	return nil, domainerrors.NotImplemented
}

func (h *PermissionsRequestHandlerImpl) DeletePermission(ctx context.Context, permissionID uuid.UUID) error {
	// TODO implement

	return domainerrors.NotImplemented
}
