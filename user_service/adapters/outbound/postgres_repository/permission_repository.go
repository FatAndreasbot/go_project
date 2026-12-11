package postgresrepository

import (
	"context"
	"database/sql"
	"time"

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

func (adp *PermissionPersistanceAdapter) GetPermissions(ctx context.Context, cursor *models.Cursor, count int) ([]*models.Permission, time.Time, error) {
	permissionData, err := adp.q.GetPermissions(ctx, sqlc_gen.GetPermissionsParams{
		CreatedAt: cursor.Timestamp,
		ID:        cursor.ID,
		Limit:     int32(count),
	})
	if err != nil {
		zap.L().Error(err.Error())
		return nil, time.Time{}, err
	}

	permissions := make([]*models.Permission, 0, len(permissionData))
	for _, permissionRecord := range permissionData {
		permissions = append(permissions, &models.Permission{
			ID:   permissionRecord.ID,
			Name: models.PermissionName(permissionRecord.Name),
		})
	}

	lastPermissionCreatedAt := permissionData[len(permissionData)-1].CreatedAt

	return permissions, lastPermissionCreatedAt, nil
}

func (adp *PermissionPersistanceAdapter) CreatePermission(ctx context.Context, name string) (*models.Permission, error) {
	tx, err := adp.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	newPermissionID, err := adp.q.WithTx(tx).CreatePermission(ctx, name)
	if err != nil {
		zap.L().Error(err.Error())
		rbErr := tx.Rollback()
		if rbErr != nil {
			zap.L().Error(rbErr.Error())
		}
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.Permission{
		ID:   newPermissionID,
		Name: models.PermissionName(name),
	}, nil
}

func (adp *PermissionPersistanceAdapter) DeletePermission(ctx context.Context, permissionID uuid.UUID) error {
	// TODO implement

	tx, err := adp.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	adp.q.WithTx(tx).DeletePermission(ctx, permissionID)
	return tx.Commit()
}
