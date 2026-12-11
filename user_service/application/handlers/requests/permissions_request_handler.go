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
	permissionRepository outgoing.PermissionRepository
}

func NewPermissionHandler(permissionRepository outgoing.PermissionRepository) *PermissionsRequestHandlerImpl {
	return &PermissionsRequestHandlerImpl{
		permissionRepository: permissionRepository,
	}
}

func (h *PermissionsRequestHandlerImpl) GetPermissions(ctx context.Context, cursor *models.Cursor, count int) ([]*models.Permission, models.Cursor, error) {
	permissions, last_created, err := h.permissionRepository.GetPermissions(ctx, cursor, count)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, models.Cursor{}, DBError
	}

	if len(permissions) == 0 {
		return nil, models.Cursor{}, domainerrors.EmptyList
	}

	nextID := permissions[len(permissions)-1].ID

	return permissions, models.Cursor{
		Timestamp: last_created,
		ID:        nextID,
	}, nil
}

func (h *PermissionsRequestHandlerImpl) GetPermission(ctx context.Context, permissionID uuid.UUID) (*models.Permission, error) {
	permission, err := h.permissionRepository.GetPermissionByID(ctx, permissionID)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, DBError
	}

	return permission, nil
}

func (h *PermissionsRequestHandlerImpl) CreatePermission(ctx context.Context, permissionName string) (*models.Permission, error) {
	permission, err := h.permissionRepository.CreatePermission(ctx, permissionName)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, DBError
	}

	return permission, nil
}

func (h *PermissionsRequestHandlerImpl) DeletePermission(ctx context.Context, permissionID uuid.UUID) error {
	if err := h.permissionRepository.DeletePermission(ctx, permissionID); err != nil {
		zap.L().Error(err.Error())
		return DBError
	}
	return nil
}
