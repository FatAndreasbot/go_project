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
	permissionHandler application.PermissionUsecase,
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
	permissionUsecase application.PermissionUsecase,
	passwordEncrypter application.PasswordEncrypter,
) (
	incoming.GroupRequestHandler,
	incoming.UserRequestHandler,
	incoming.LoginRequestHandler,
	incoming.PermissionHander,
) {
	loginHandler := requests.NewLoginRequestHandler(
		userRepository,
		groupRepository,

		sessionHandler,
		jwtHandler,
		passwordEncrypter,
	)
	groupHandler := requests.NewGroupRequestHandler(
		groupRepository, permissionRepository, permissionUsecase,
	)
	userHandler := requests.NewUserRequestHandler(
		userRepository, permissionUsecase, passwordEncrypter,
	)

	permissionHandler := requests.NewPermissionHandler(permissionRepository)

	return groupHandler, userHandler, loginHandler, permissionHandler
}
