package middleware

import (
	"context"
	"errors"
	"log"
	"slices"

	domainerrors "github.com/FatAndreasbot/go_project/user_service/domain/errors"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/ports/application"
	"github.com/FatAndreasbot/go_project/user_service/ports/incoming"
	"github.com/FatAndreasbot/go_project/user_service/ports/outgoing"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MiddlewareGenerator struct {
	jwtHandler        application.JWTUsecasePort
	sessionHander     outgoing.SessionHandler
	permissionHandler application.PermissionHandlerPort

	getEndpoint func(context.Context) (string, error)
	getToken    func(context.Context) (string, error)
}

func NewMiddlewareGenerator(
	jwtHandler application.JWTUsecasePort,
	sessionHander outgoing.SessionHandler,
	permissionHandler application.PermissionHandlerPort,
	getEndpoint func(context.Context) (string, error),
	getToken func(context.Context) (string, error),
) incoming.Middleware {
	return &MiddlewareGenerator{
		jwtHandler:        jwtHandler,
		sessionHander:     sessionHander,
		permissionHandler: permissionHandler,
		getEndpoint:       getEndpoint,
		getToken:          getToken,
	}
}

func (mg *MiddlewareGenerator) GetAuthFunction(publicMethods []string) models.Interceptor {

	return func(ctx context.Context) (context.Context, error) {
		jwtHandler := mg.jwtHandler
		sessionHandler := mg.sessionHander

		method, err := mg.getEndpoint(ctx)
		if err != nil {
			return ctx, err
		}

		if slices.Contains(publicMethods, method) {
			return ctx, nil
		}

		token, err := mg.getToken(ctx)
		if err != nil {
			return ctx, errors.Join(err, errors.New("could not find jwt"))
		}

		sessionID, _, err := jwtHandler.DecodeAccessJWT(ctx, token)
		if err != nil {
			zap.L().Error(err.Error())
			return ctx, errors.New("error when reading parsing sessionID")
		}

		if err := sessionHandler.CheckSession(ctx, sessionID); err != nil {
			return ctx, err
		}

		ctx = context.WithValue(ctx, models.SesssionDataKey, sessionID)
		return ctx, nil
	}
}

func (mg *MiddlewareGenerator) GetPermissionFunction(
	permissionSettigns map[string]models.PermissionName,
	publicMethods []string,
) models.Interceptor {
	return func(ctx context.Context) (context.Context, error) {
		// TODO read JWT for permission check instead of DB or cache

		method, err := mg.getEndpoint(ctx)
		if err != nil {
			return ctx, err
		}
		sessionID, ok := ctx.Value(models.SesssionDataKey).(uuid.UUID)
		if !ok {
			if slices.Contains(publicMethods, method) {
				return ctx, nil
			}
			log.Default().Printf("endoint %s has no associated permission\n", method)
			return ctx, errors.New("unautorized")
		}

		if !mg.permissionHandler.HasPermission(ctx, sessionID, permissionSettigns[method]) {
			return ctx, domainerrors.NotEnoughPermission
		}

		return ctx, nil
	}
}
