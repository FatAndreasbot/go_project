package project_init

import (
	"fmt"
	"net"
	proto "proto/user_service/v1"

	grpcadapter "github.com/FatAndreasbot/go_project/user_service/adapters/inbound/grpc_adapter"
	"github.com/FatAndreasbot/go_project/user_service/adapters/inbound/middleware"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/ports/application"
	"github.com/FatAndreasbot/go_project/user_service/ports/incoming"
	"github.com/FatAndreasbot/go_project/user_service/ports/outgoing"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"google.golang.org/grpc"
)

func setupIncomingAdapters(
	config *models.ConfigOptions,

	groupHandler incoming.GroupRequestHandler,
	userHandler incoming.UserRequestHandler,
	loginHandler incoming.LoginRequestHandler,
	permissionHandler incoming.PermissionHander,

	sessionHandler outgoing.SessionHandler,

	permissionUsecase application.PermissionUsecase,
	jwtHandler application.JWTUsecasePort,
) error {
	port := config.GetPort()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}

	var middlewareGenerator incoming.Middleware

	middlewareGenerator = middleware.NewMiddlewareGenerator(
		jwtHandler,
		sessionHandler,
		permissionUsecase,
		grpcadapter.GetEndpoint,
		grpcadapter.GetToken,
	)

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			auth.UnaryServerInterceptor(
				auth.AuthFunc(
					middlewareGenerator.GetAuthFunction(grpcadapter.PublicMethods),
				),
			),
			auth.UnaryServerInterceptor(
				auth.AuthFunc(
					middlewareGenerator.GetPermissionFunction(
						grpcadapter.PermissionSettings,
						grpcadapter.PublicMethods,
					),
				),
			),
		),
	)

	serverAdapter := grpcadapter.NewServer(
		groupHandler, userHandler, loginHandler, permissionHandler,
	)

	proto.RegisterUserServiceServer(grpcServer, serverAdapter)

	setupTerminationCallback(func() {
		grpcServer.GracefulStop()
		// serverAdapter.Shutdown()
		listener.Close()
	})

	fmt.Printf("starting server at localhost:%d\n", port)
	return grpcServer.Serve(listener)
}
