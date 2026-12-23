package grpc

import (
	v1 "proto/common/v1"
	"spot_instrument_service/domain/auxillary_models"
	"spot_instrument_service/domain/models"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func protoCursorToDomainCursor(cursor *v1.PaginationCursor) (*auxillary_models.Cursor, error) {
	if cursor == nil {
		return nil, nil
	}

	cursorID, err := uuid.Parse(cursor.GetId())
	if err != nil {
		return nil, err
	}

	return &auxillary_models.Cursor{
		Timestamp: cursor.GetCreatedAt().AsTime(),
		ID:        cursorID,
	}, nil
}

func domainCursorToProtoCursor(cursor *auxillary_models.Cursor) *v1.PaginationCursor {
	return &v1.PaginationCursor{
		CreatedAt: timestamppb.New(cursor.Timestamp),
		Id:        cursor.ID.String(),
	}
}

func domainMarketToProtoCursor(market *models.Market) *v1.Market {
	return &v1.Market{
		Id:        market.ID.String(),
		Name:      market.Name,
		Enabled:   market.Enabled,
		DeletedAt: timestamppb.New(market.DeletedAt),
	}
}
