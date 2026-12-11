package postgresrepository

import (
	"context"
	"database/sql"

	domainerrors "github.com/FatAndreasbot/go_project/user_service/domain/errors"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/infra/postgresql/sqlc_gen"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PermissionPersistanceAdapter struct {
	conn *sql.DB
	q    *sqlc_gen.Queries
}

func NewPermissionPersistanceAdapter(conn *sql.DB) *PermissionPersistanceAdapter {
	return &PermissionPersistanceAdapter{
		conn: conn,
		q:    sqlc_gen.New(conn),
	}
}

func (adp *PermissionPersistanceAdapter) GetPermissionByID(ctx context.Context, permissionID uuid.UUID) (*models.Permission, error) {
	permissionData, err := adp.q.GetPermissionByID(ctx, permissionID)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, err
	}

	return &models.Permission{
		ID:   permissionData.ID,
		Name: models.PermissionName(permissionData.Name),
	}, nil
}

func (adp *PermissionPersistanceAdapter) GetPermissions(ctx context.Context, cursor *models.Cursor, count int) ([]*models.Permission, error) {
	// TODO ser cursor
	permissionData, err := adp.q.GetAllPermissions(ctx)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, err
	}

	permissions := make([]*models.Permission, 0, len(permissionData))
	for _, permissionRecord := range permissionData {
		permissions = append(permissions, &models.Permission{
			ID:   permissionRecord.ID,
			Name: models.PermissionName(permissionRecord.Name),
		})
	}

	return permissions, nil
}

func (adp *PermissionPersistanceAdapter) CreatePermission(ctx context.Context, name string) (*models.Permission, error) {
	// TODO implement

	return nil, domainerrors.NotImplemented
}

func (adp *PermissionPersistanceAdapter) DeletePermission(ctx context.Context, permissionID uuid.UUID) error {
	// TODO implement

	return domainerrors.NotImplemented
}
