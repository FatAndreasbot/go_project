package outbound

import (
	"context"
	"spot_instrument_service/domain/auxillary_models"
	"spot_instrument_service/domain/models"

	"github.com/google/uuid"
)

// TODO an interface for the long-term storage adapter (database)

type MarketRepository interface {
	GetAllowedMarkets(ctx context.Context, permissions []*models.Permission, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error)

	Getmarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error)
	GetMarket(ctx context.Context, id uuid.UUID) (*models.Market, error)
	CreateMarket(ctx context.Context, marketData *models.MarketData) (*models.Market, error)
	UpdateMarket(ctx context.Context, id uuid.UUID, marketData *models.MarketData) error
	DeleteMarket(ctx context.Context, id uuid.UUID) error
}
