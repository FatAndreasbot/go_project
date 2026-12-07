package handlers_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/FatAndreasbot/go_project/user_service/application/usecases"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/infra/config"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func prepareTestData() (*models.User, *usecases.JWTHandler) {
	config, err := config.LoadConfig("../../../.env")
	if err != nil {
		zap.L().Error(err.Error())
	}

	user := models.User{
		ID:      uuid.New(),
		Email:   "test@example.com",
		GroupID: uuid.New(),
	}

	return &user, usecases.NewJWTHandler(config)
}

func TestJWTEncoding(t *testing.T) {
	user, jwtHandler := prepareTestData()
	ctx := context.Background()

	jwt, _, err := jwtHandler.EncodeAccessJWT(ctx, user.ID, &models.JWTSubjectData{
		UserID:          user.ID,
		PermissionNames: []models.PermissionName{},
	})
	if err != nil {
		t.Error(err.Error())
	}
	t.Log(jwt)
}

func TestJWTDecoding(t *testing.T) {
	user, jwtHandler := prepareTestData()
	ctx := context.Background()

	jwt, _, err := jwtHandler.EncodeAccessJWT(ctx, user.ID, &models.JWTSubjectData{
		UserID:          user.ID,
		PermissionNames: []models.PermissionName{},
	})

	if err != nil {
		t.Error(err.Error())
	}

	userID, err := jwtHandler.DecodeJWT(ctx, jwt)
	if err != nil {
		t.Error(err.Error())
	}

	if userID != user.ID {
		t.Error("could not retrieve userID")
	}
}

func TestJWTTimeout(t *testing.T) {
	user, jwtHandler := prepareTestData()
	ctx := context.Background()

	jwt, _, err := jwtHandler.EncodeAccessJWT(ctx, user.ID, &models.JWTSubjectData{
		UserID:          user.ID,
		PermissionNames: []models.PermissionName{},
	})
	if err != nil {
		t.Error(err.Error())
	}
	expTime, err := config.GetConfig(config.AccessJWTExpiration)
	if err != nil {
		t.Error(err.Error())
	}
	timeToSleepSeconds, err := strconv.Atoi(expTime)
	if err != nil {
		t.Error(err.Error())
	}

	t.Logf("sleeping for %d seconds", timeToSleepSeconds+1)

	time.Sleep(time.Second * time.Duration(timeToSleepSeconds+1))

	_, err = jwtHandler.DecodeJWT(ctx, jwt)
	if err == nil {
		t.Error("expected to fail")
	}
	t.Log(err.Error())
}

func TestAccessJWTDecoding(t *testing.T) {
	user, handler := prepareTestData()
	sessionID, _ := uuid.NewRandom()
	ctx := context.Background()

	jwt, _, err := handler.EncodeAccessJWT(ctx, sessionID, &models.JWTSubjectData{
		UserID: user.ID,
		PermissionNames: []models.PermissionName{
			models.UserRead, models.UserCreate, models.UserDelete,
		},
	})
	if err != nil {
		t.Error(err.Error())
	}

	sessionID2, subData, err := handler.DecodeAccessJWT(ctx, jwt)
	if err != nil {
		t.Error(err.Error())
	}

	if sessionID != sessionID2 {
		t.Error("sessionIDs are not the same")
	}

	if user.ID != subData.UserID {
		t.Error("userIDs are not the same")
	}

}
