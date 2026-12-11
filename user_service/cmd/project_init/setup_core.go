package project_init

import (
	"fmt"
	"os"

	"github.com/FatAndreasbot/go_project/user_service/infra/config"
	"go.uber.org/zap"
)

func SetupApplictaion(options *LaunchOptions) error {

	config, err := config.LoadConfig(options.EnvPath)
	if err != nil {
		fmt.Println(os.Getwd())
		zap.L().Error(err.Error())
	}

	userRepo, groupRepo, permissionRepo, session, err := SetupOutgoingAdapters(config)
	if err != nil {
		return err
	}

	jwtHandler, permissionUsecase, passwordEncrypter := SetupBaseHandlers(
		config,
		userRepo,
		groupRepo,
	)

	groupRequests, userRequests, loginRequests, permissionRequests := SetupHandlers(
		userRepo, session, groupRepo, permissionRepo,
		jwtHandler, permissionUsecase, passwordEncrypter,
	)

	return setupIncomingAdapters(
		config,
		groupRequests, userRequests, loginRequests, permissionRequests,
		session, permissionUsecase, jwtHandler,
	)
}
