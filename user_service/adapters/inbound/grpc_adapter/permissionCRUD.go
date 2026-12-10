package grpcadapter

import (
	"context"
	proto "proto/user_service/v1"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Server) GetAllPermissions(ctx context.Context, req *emptypb.Empty) (*proto.GetPermissionsResponse, error) {
	if !s.listening.Load() {
		return nil, status.Error(codes.Unavailable, "server is shutting down")
	}
	s.requestsInProgressCounter.Add(1)
	defer s.requestsInProgressCounter.Add(-1)

	permissions, err := s.groupHandler.GetAllPermissions(ctx)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.Internal, "unexpected error")
	}

	permissionsProto := domainPermossionsToProtoPermissions(permissions)

	return &proto.GetPermissionsResponse{
		Permissions: permissionsProto,
	}, nil
}

func (s *Server) CreatePermission(context.Context, *proto.CreatePermissionRequest) (*proto.CreatePermissionResponse, error)

func (s *Server) GetPermissions(context.Context, *proto.GetPermissionsRequest) (*proto.GetPermissionsResponse, error)

func (s *Server) GetPermission(context.Context, *proto.GetPermissionRequest) (*proto.GetPermissionResponse, error)

func (s *Server) DeletePermission(context.Context, *proto.DeletePermissionRequest) (*emptypb.Empty, error)
