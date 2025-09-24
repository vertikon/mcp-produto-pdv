package domain

import (
	"time"
	"github.com/google/uuid"
)

type Stock struct {
	ID        uuid.UUID `json:"id" db:"id"`
	TenantID  uuid.UUID `json:"tenant_id" db:"tenant_id"`
	ProductID uuid.UUID `json:"product_id" db:"product_id"`
	Quantity  int       `json:"quantity" db:"quantity"`
	Reserved  int       `json:"reserved" db:"reserved"`
	Available int       `json:"available" db:"available"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type StockMovement struct {
	ID          uuid.UUID         `json:"id" db:"id"`
	TenantID    uuid.UUID         `json:"tenant_id" db:"tenant_id"`
	ProductID   uuid.UUID         `json:"product_id" db:"product_id"`
	Quantity    int               `json:"quantity" db:"quantity"`
	Type        StockMovementType `json:"type" db:"type"`
	Reference   string            `json:"reference" db:"reference"`
	Description string            `json:"description" db:"description"`
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
}

type StockMovementType string

const (
	StockMovementTypeIn     StockMovementType = "in"
	StockMovementTypeOut    StockMovementType = "out"
	StockMovementTypeReserve StockMovementType = "reserve"
	StockMovementTypeRelease StockMovementType = "release"
)