package handlers

import (
	"context"
	"spot_instrument_service/domain/auxillary_models"
	"spot_instrument_service/domain/models"

	"github.com/google/uuid"
)

type RequestHandler struct {
}

func (r *RequestHandler) ViewMarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error) {
	panic("TODO: Implement")
}

func (r *RequestHandler) GetMarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error) {
	panic("TODO: Implement")
}

func (r *RequestHandler) Getmarket(ctx context.Context, ID uuid.UUID) (*models.Market, error) {
	panic("TODO: Implement")
}

func (r *RequestHandler) Createmarket(ctx context.Context, newMarketName string, marketPermission uuid.UUID) error {
	panic("TODO: Implement")
}

func (r *RequestHandler) DeleteMarket(ctx context.Context, id uuid.UUID) error {
	panic("TODO: Implement")
}

func (r *RequestHandler) UpdateMarket(ctx context.Context, marketID uuid.UUID, newName *string, isEnabled *bool) {
	panic("TODO: Implement")
}
