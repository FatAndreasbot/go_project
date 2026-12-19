package inbound

import (
	"spot_instrument_service/domain/auxillary"
	"spot_instrument_service/domain/models"

	"github.com/google/uuid"
)

// TODO interface for the incomming requests handler
type ServiceRequestHandler interface {
	ViewMarkets(cursor auxillary.Cursor) ([]models.Market, error)

	GetMarkets()
	Getmarket(ID uuid.UUID)
	Createmarket(marker models.Market)
	DeleteMarket(id uuid.UUID)
	UpdateMarket()
}
