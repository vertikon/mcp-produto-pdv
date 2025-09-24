package services

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"modil/platform/services/mcp-produto-pdv/internal/domain"
)

type SaleService struct {
	db            *sql.DB
	inventoryClient InventoryClient
	pricingClient   PricingClient
}

type InventoryClient interface {
	CheckStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) (bool, error)
	ReserveStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) error
	ReleaseStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) error
}

type PricingClient interface {
	GetPrice(ctx context.Context, tenantID, productID uuid.UUID) (float64, error)
}

func NewSaleService(db *sql.DB, inventoryClient InventoryClient, pricingClient PricingClient) *SaleService {
	return &SaleService{
		db:              db,
		inventoryClient: inventoryClient,
		pricingClient:   pricingClient,
	}
}

func (s *SaleService) CreateSale(ctx context.Context, tenantID, cashierID uuid.UUID, items []domain.SaleItem) (*domain.Sale, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	sale := &domain.Sale{
		ID:        uuid.New(),
		TenantID:  tenantID,
		CashierID: cashierID,
		Status:    string(domain.SaleStatusPending),
		Items:     items,
	}

	var total float64
	for i, item := range items {
		price, err := s.pricingClient.GetPrice(ctx, tenantID, item.ProductID)
		if err != nil {
			return nil, err
		}

		available, err := s.inventoryClient.CheckStock(ctx, tenantID, item.ProductID, item.Quantity)
		if err != nil {
			return nil, err
		}
		if !available {
			return nil, ErrInsufficientStock
		}

		item.UnitPrice = price
		item.Total = price * float64(item.Quantity)
		total += item.Total
		sale.Items[i] = item
	}

	sale.Total = total

	_, err = tx.ExecContext(ctx, 
		`INSERT INTO sales (id, tenant_id, cashier_id, total, status, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4, $5, NOW(), NOW())`,
		sale.ID, sale.TenantID, sale.CashierID, sale.Total, sale.Status)
	if err != nil {
		return nil, err
	}

	for _, item := range sale.Items {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO sale_items (id, sale_id, product_id, quantity, unit_price, total) 
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			uuid.New(), sale.ID, item.ProductID, item.Quantity, item.UnitPrice, item.Total)
		if err != nil {
			return nil, err
		}

		err = s.inventoryClient.ReserveStock(ctx, tenantID, item.ProductID, item.Quantity)
		if err != nil {
			return nil, err
		}
	}

	return sale, tx.Commit()
}

var ErrInsufficientStock = domain.NewDomainError("insufficient_stock", "Insufficient stock for product")