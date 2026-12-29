package models

import (
	"time"

	"github.com/google/uuid"
)

type Market struct {
	ID                 uuid.UUID
	RequiredPermission uuid.UUID
	Name               string
	Enabled            bool
	DeletedAt          time.Time
	CreatedAt          time.Time
}

type MarketData struct {
	ReqiredPerminssion *uuid.UUID
	Name               *string
	Enabled            *bool
}
