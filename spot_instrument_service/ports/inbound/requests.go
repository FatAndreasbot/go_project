package inbound

import (
	"spot_instrument_service/domain/auxillary_models"
	"spot_instrument_service/domain/models"

	"github.com/google/uuid"
)

// TODO interface for the incomming requests handler
type ServiceRequestHandler interface {
	ViewMarkets(cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error)

	GetMarkets(cursor *auxillary_models.Cursor) ([]*models.Market, *auxillary_models.Cursor, error)
	Getmarket(ID uuid.UUID)
	Createmarket(marker models.Market)
	DeleteMarket(id uuid.UUID)
	UpdateMarket()
}
