package handlers

import (
	"context"
	"spot_instrument_service/domain/auxillary_models"
	"spot_instrument_service/domain/domainerrors"
	"spot_instrument_service/domain/models"
	"spot_instrument_service/ports/outbound"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type RequestHandler struct {
	userService   outbound.UserServicePort
	marketStorage outbound.MarketRepository
}

func (r *RequestHandler) ViewMarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error) {
	permissions, err := r.userService.GetUserPermissions(ctx)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, nil, domainerrors.UserServiceError
	}

	markets, next, err := r.marketStorage.GetAllowedMarkets(ctx, permissions, cursor)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, nil, domainerrors.DBError
	}

	return markets, next, nil
}

func (r *RequestHandler) GetMarkets(ctx context.Context, cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error) {
	markets, next, err := r.marketStorage.Getmarkets(ctx, cursor)

	if err != nil {
		zap.L().Error(err.Error())
		return nil, nil, domainerrors.DBError
	}

	return markets, next, nil
}

func (r *RequestHandler) Getmarket(ctx context.Context, id uuid.UUID) (*models.Market, error) {
	market, err := r.marketStorage.GetMarket(ctx, id)

	if err != nil {
		zap.L().Error(err.Error())
		return nil, domainerrors.DBError
	}

	return market, nil
}

func (r *RequestHandler) Createmarket(ctx context.Context, marketData *models.MarketData) error {
	_, err := r.marketStorage.CreateMarket(ctx, marketData)

	if err != nil {
		zap.L().Error(err.Error())
		return domainerrors.DBError
	}

	return nil
}

func (r *RequestHandler) DeleteMarket(ctx context.Context, id uuid.UUID) error {
	err := r.marketStorage.DeleteMarket(ctx, id)

	if err != nil {
		zap.L().Error(err.Error())
		return domainerrors.DBError
	}

	return nil
}

func (r *RequestHandler) UpdateMarket(ctx context.Context, marketID uuid.UUID, marketData *models.MarketData) error {
	err := r.marketStorage.UpdateMarket(ctx, marketID, marketData)
	if err != nil {
		zap.L().Error(err.Error())

		return domainerrors.DBError
	}
	// TODO: Implement
	return nil
}
