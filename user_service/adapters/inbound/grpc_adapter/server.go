package grpcadapter

import (
	proto_common "proto/common/v1"
	v1 "proto/common/v1"
	proto "proto/user_service/v1"
	"sync/atomic"
	"time"

	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/FatAndreasbot/go_project/user_service/ports/incoming"
	"github.com/google/uuid"
)

type Server struct {
	proto.UnimplementedUserServiceServer
	loginHandler      incoming.LoginRequestHandler
	userHandler       incoming.UserRequestHandler
	groupHandler      incoming.GroupRequestHandler
	permissionHandler incoming.PermissionHander

	requestsInProgressCounter atomic.Int32
	listening                 atomic.Bool
}

func NewServer(
	groupHandler incoming.GroupRequestHandler,
	userHandler incoming.UserRequestHandler,
	loginHandler incoming.LoginRequestHandler,
	paermissionHandler incoming.PermissionHander,
) *Server {
	s := Server{
		loginHandler:      loginHandler,
		userHandler:       userHandler,
		groupHandler:      groupHandler,
		permissionHandler: paermissionHandler,
	}

	s.listening.Store(true)
	s.requestsInProgressCounter.Store(0)

	return &s
}

func convertCursor(cursor *proto_common.PaginationCursor) (*models.Cursor, error) {
	var objectID uuid.UUID
	var timestamp time.Time
	var err error

	if cursor == nil {
		objectID = uuid.Nil
		timestamp = time.Time{}
	} else {
		objectID, err = uuid.Parse(cursor.GetId())
		if err != nil {
			return nil, err
		}

		timestamp = cursor.GetCreatedAt().AsTime()
	}

	converted := models.Cursor{
		Timestamp: timestamp,
		ID:        objectID,
	}
	return &converted, nil
}

func domainPermossionsToProtoPermissions(domianPermissions []*models.Permission) []*proto_common.UserPermission {
	permissions := make([]*proto_common.UserPermission, 0, len(domianPermissions))

	for _, domianPermission := range domianPermissions {
		permissions = append(permissions, &proto_common.UserPermission{
			PermissionId: domianPermission.ID.String(),
			Name:         string(domianPermission.Name),
		})
	}

	return permissions
}

// im gonna leave it in case ill need that one day
func protoPermissionToDomainPermissions(protoPermissions []*v1.UserPermission) ([]*models.Permission, error) {
	permissions := make([]*models.Permission, 0, len(protoPermissions))

	for _, protoPermission := range protoPermissions {
		permissionID, err := uuid.Parse(protoPermission.GetPermissionId())
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, &models.Permission{
			ID:   permissionID,
			Name: models.PermissionName(protoPermission.GetName()),
		})
	}

	return permissions, nil
}

// ill leave it commnented out just in case ill actually need it
// func (s *Server) Shutdown() {
// 	s.listening.Store(false)

// 	for s.requestsInProgressCounter.Load() > 0 {
// 		time.Sleep(time.Millisecond * 200)
// 	}
// }
