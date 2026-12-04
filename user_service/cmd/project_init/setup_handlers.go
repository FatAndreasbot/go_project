package project_init

import (
	"github.com/FatAndreasbot/go_project/user_service/application/handlers/requests"
	"github.com/FatAndreasbot/go_project/user_service/application/usecases"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/ports/application"
	"github.com/FatAndreasbot/go_project/user_service/ports/incoming"
	"github.com/FatAndreasbot/go_project/user_service/ports/outgoing"
)

func SetupBaseHandlers(
	config *models.ConfigOptions,
	userRepository outgoing.UserRepository,
	groupRepository outgoing.GroupRepository,
) (
	jwtHandler application.JWTUsecasePort,
	permissionHandler application.PermissionHandlerPort,
	passwordEncryptionHandler application.PasswordEncrypter,
) {
	jwt := usecases.NewJWTHandler(config)
	permissions := usecases.NewPermissionHander(
		userRepository,
		groupRepository,
	)

	passwordEncrypter := usecases.BcryptPasswordEncrypter{}

	return jwt, permissions, passwordEncrypter
}

func SetupHandlers(
	userRepository outgoing.UserRepository,
	sessionHandler outgoing.SessionHandler,
	groupRepository outgoing.GroupRepository,
	permissionRepository outgoing.PermissionRepository,

	jwtHandler application.JWTUsecasePort,
	permissionHandler application.PermissionHandlerPort,
	passwordEncrypter application.PasswordEncrypter,
) (
	incoming.GroupRequestHandler,
	incoming.UserRequestHandler,
	incoming.LoginRequestHandler,
) {
	loginHandler := requests.NewLoginRequestHandler(
		userRepository,
		groupRepository,

		sessionHandler,
		jwtHandler,
		passwordEncrypter,
	)
	groupHandler := requests.NewGroupRequestHandler(
		groupRepository, permissionRepository, permissionHandler,
	)
	userHandler := requests.NewUserRequestHandler(
		userRepository, permissionHandler, passwordEncrypter,
	)

	return groupHandler, userHandler, loginHandler
}
