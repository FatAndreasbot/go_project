package postgresrepository

import (
	"context"
	"database/sql"
	"errors"

	domainerrors "github.com/FatAndreasbot/go_project/user_service/domain/errors"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/infra/postgresql/sqlc_gen"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserPersistanceAdapter struct {
	conn *sql.DB
	q    *sqlc_gen.Queries
}

func NewUserPersistanceAdapter(conn *sql.DB) *UserPersistanceAdapter {
	return &UserPersistanceAdapter{
		conn: conn,
		q:    sqlc_gen.New(conn),
	}
}

func (adp *UserPersistanceAdapter) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	userData, err := adp.q.GetUserDataByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domainerrors.NotFound
		}
		return nil, err
	}

	return &models.User{
		ID:        userData.ID,
		Email:     userData.Email,
		GroupID:   userData.GroupID,
		CreatedAt: userData.CreatedAt,
	}, nil
}

func (adp *UserPersistanceAdapter) GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	userData, err := adp.q.GetUserDataByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        userData.ID,
		Email:     userData.Email,
		GroupID:   userData.GroupID,
		CreatedAt: userData.CreatedAt,
	}, nil
}

func (adp *UserPersistanceAdapter) GetUsers(ctx context.Context, cursor *models.Cursor, count int) ([]*models.User, error) {
	userData, err := adp.q.GetUserList(ctx, sqlc_gen.GetUserListParams{
		CreatedAt: cursor.Timestamp,
		Limit:     int32(count),
		ID:        cursor.ID,
	})
	if err != nil {
		return nil, err
	}

	userList := make([]*models.User, 0, count)

	for _, userRecord := range userData {
		userList = append(userList, &models.User{
			ID:        userRecord.ID,
			Email:     userRecord.Email,
			GroupID:   userRecord.GroupID,
			CreatedAt: userRecord.CreatedAt,
		})
	}

	return userList, nil
}

func (adp *UserPersistanceAdapter) CreateUser(ctx context.Context, userData *models.UserData, passwordHash string) (*models.User, error) {
	tx, err := adp.conn.BeginTx(ctx, nil)

	if err != nil {
		return nil, err
	}

	user := models.User{
		Email:   userData.Email,
		GroupID: userData.GroupID,
	}

	dbData, err := adp.q.WithTx(tx).CreateUser(ctx, sqlc_gen.CreateUserParams{
		Email:          user.Email,
		PasswordHash:   passwordHash,
		GroupID:        user.GroupID,
		IdempotencyKey: userData.IdempotencyKey,
	})
	if err != nil {
		rbErr := tx.Rollback()
		if rbErr != nil {
			zap.L().Error(rbErr.Error())
		}
		return nil, err
	}

	user.CreatedAt = dbData.CreatedAt
	user.ID = dbData.ID

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &user, nil
}

func (adp *UserPersistanceAdapter) UpdateUser(ctx context.Context, userData *models.UserUpdateRequestData) error {
	tx, err := adp.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	newEmail := sql.NullString{
		Valid: false,
	}
	newGroupID := uuid.NullUUID{
		Valid: false,
	}
	if userData.NewEmail != nil {
		newEmail.Valid = true
		newEmail.String = *userData.NewEmail
	}
	if userData.NewGroupID == nil {
		newGroupID.Valid = true
		newGroupID.UUID = *userData.NewGroupID
	}

	_, err = adp.q.WithTx(tx).UpdateUser(ctx, sqlc_gen.UpdateUserParams{
		Email:   newEmail,
		GroupID: newGroupID,
		ID:      userData.UserToChangeID,
	})

	if err != nil {
		rbErr := tx.Rollback()
		if rbErr != nil {
			zap.L().Error(rbErr.Error())
		}
		return err
	}

	return tx.Commit()
}

func (adp *UserPersistanceAdapter) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	tx, err := adp.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	err = adp.q.WithTx(tx).DeleteUser(ctx, userID)
	if err != nil {
		rbErr := tx.Rollback()
		if rbErr != nil {
			zap.L().Error(rbErr.Error())
		}
		return err
	}

	return tx.Commit()
}

func (adp *UserPersistanceAdapter) UpdatePassword(ctx context.Context, userID uuid.UUID, newPasswordHash string) error {
	tx, err := adp.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	_, err = adp.q.WithTx(tx).UpdatePassword(ctx, sqlc_gen.UpdatePasswordParams{
		PasswordHash: newPasswordHash,
		ID:           userID,
	})
	if err != nil {
		rbErr := tx.Rollback()
		if rbErr != nil {
			zap.L().Error(rbErr.Error())
		}
		return err
	}

	return tx.Commit()
}

func (adp *UserPersistanceAdapter) GetPasswordHash(ctx context.Context, userID uuid.UUID) (string, error) {
	userdata, err := adp.q.GetUserDataByID(ctx, userID)
	if err != nil {
		return "", err
	}

	return userdata.PasswordHash, nil
}
