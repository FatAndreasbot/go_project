package requests

import (
	"context"

	domainerrors "github.com/FatAndreasbot/go_project/user_service/domain/errors"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/ports/outgoing"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PermissionsRequestHandlerImpl struct {
	repository outgoing.PermissionRepository
}

func (h *PermissionsRequestHandlerImpl) GetPermissions(ctx context.Context, cursor *models.Cursor, count int) ([]*models.Permission, models.Cursor, error) {
	permissions, err := h.repository.GetPermissions(ctx, cursor, count)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, models.Cursor{}, DBError
	}

	if len(permissions) == 0 {
		return nil, models.Cursor{}, domainerrors.EmptyList
	}

	next := groups[len(groups)-1].CreatedAt
	nextID := permissions[len(permissions)-1].ID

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
