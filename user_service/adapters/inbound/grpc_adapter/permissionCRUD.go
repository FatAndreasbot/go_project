package grpcadapter

import (
	"context"
	v1 "proto/common/v1"
	proto "proto/user_service/v1"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Server) GetPermissions(ctx context.Context, req *proto.GetPermissionsRequest) (*proto.GetPermissionsResponse, error) {
	limit := int(req.GetLimit())
	cursor, err := convertCursor(req.GetNextCursor())
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.InvalidArgument, "could not parse uuid")
	}

	permissions, next, err := s.permissionHandler.GetPermissions(ctx, cursor, limit)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.Internal, "unexpected error")
	}

	proto_permissions := domainPermossionsToProtoPermissions(permissions)

	return &proto.GetPermissionsResponse{
		Permissions: proto_permissions,
		NextCursor: &v1.PaginationCursor{
			CreatedAt: timestamppb.New(next.Timestamp),
			Id:        next.ID.String(),
		},
	}, nil
}

func (s *Server) CreatePermission(context.Context, *proto.CreatePermissionRequest) (*proto.CreatePermissionResponse, error)

func (s *Server) GetPermission(context.Context, *proto.GetPermissionRequest) (*proto.GetPermissionResponse, error)

func (s *Server) DeletePermission(context.Context, *proto.DeletePermissionRequest) (*emptypb.Empty, error)
