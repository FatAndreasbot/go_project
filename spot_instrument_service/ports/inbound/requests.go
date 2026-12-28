package inbound

import (
	"context"
	"spot_instrument_service/domain/auxillary_models"
	"spot_instrument_service/domain/models"

	"github.com/google/uuid"
)

type ServiceRequestHandler interface {
	ViewMarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error)

	GetMarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error)
	Getmarket(ctx context.Context, ID uuid.UUID) (*models.Market, error)
	Createmarket(ctx context.Context, newMarketName string, marketPermission uuid.UUID) error
	DeleteMarket(ctx context.Context, id uuid.UUID) error
	UpdateMarket(ctx context.Context, marketID uuid.UUID, newName *string, isEnabled *bool) error
}
