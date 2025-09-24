package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

type WhatsAppMessageType string

const (
	MessageTypeText    WhatsAppMessageType = "text"
	MessageTypeOrder   WhatsAppMessageType = "order"
	MessageTypePayment WhatsAppMessageType = "payment"
	MessageTypeCatalog WhatsAppMessageType = "catalog"
)

type WhatsAppMessage struct {
	Type    WhatsAppMessageType `json:"type"`
	From    string              `json:"from"`
	To      string              `json:"to"`
	Payload interface{}         `json:"payload"`
}

type InventoryClient interface {
	CheckStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) (bool, error)
	ReserveStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) error
}

type PricingClient interface {
	GetPrice(ctx context.Context, tenantID, productID uuid.UUID) (float64, error)
}

type PaymentsClient interface {
	ProcessPayment(ctx context.Context, tenantID uuid.UUID, amount float64, method string) (*PaymentResult, error)
}

type InvoicingClient interface {
	GenerateInvoice(ctx context.Context, tenantID, saleID uuid.UUID) (*Invoice, error)
}

type AuthClient interface {
	ValidateToken(ctx context.Context, token string) (*User, error)
	GetTenantByPhone(ctx context.Context, phone string) (*Tenant, error)
}

type PaymentResult struct {
	ID        uuid.UUID `json:"id"`
	Status    string    `json:"status"`
	Reference string    `json:"reference"`
}

type Invoice struct {
	ID     uuid.UUID `json:"id"`
	Number string    `json:"number"`
	URL    string    `json:"url"`
}

type User struct {
	ID       uuid.UUID `json:"id"`
	TenantID uuid.UUID `json:"tenant_id"`
	Name     string    `json:"name"`
}

type Tenant struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Orchestrator struct {
	nats      *nats.Conn
	Inventory InventoryClient
	Pricing   PricingClient
	Payments  PaymentsClient
	Invoicing InvoicingClient
	Auth      AuthClient
}

func NewOrchestrator(natsConn *nats.Conn, inventory InventoryClient, pricing PricingClient, payments PaymentsClient, invoicing InvoicingClient, auth AuthClient) *Orchestrator {
	return &Orchestrator{
		nats:      natsConn,
		Inventory: inventory,
		Pricing:   pricing,
		Payments:  payments,
		Invoicing: invoicing,
		Auth:      auth,
	}
}

func (o *Orchestrator) ProcessMessage(ctx context.Context, msg WhatsAppMessage) error {
	switch msg.Type {
	case MessageTypeText:
		return o.handleText(ctx, msg)
	case MessageTypeOrder:
		return o.handleOrder(ctx, msg)
	case MessageTypePayment:
		return o.handlePayment(ctx, msg)
	case MessageTypeCatalog:
		return o.handleCatalog(ctx, msg)
	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (o *Orchestrator) handleText(ctx context.Context, msg WhatsAppMessage) error {
	tenant, err := o.Auth.GetTenantByPhone(ctx, msg.From)
	if err != nil {
		return o.sendMessage(msg.From, "Não foi possível identificar sua conta. Entre em contato com o suporte.")
	}

	textData, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid text payload")
	}

	text, exists := textData["text"].(string)
	if !exists {
		return fmt.Errorf("text field not found in payload")
	}

	if text == "/catalogo" || text == "/produtos" {
		return o.sendCatalog(ctx, tenant.ID, msg.From)
	}

	return o.sendMessage(msg.From, "Olá! Digite /catalogo para ver nossos produtos ou /ajuda para mais opções.")
}

func (o *Orchestrator) handleOrder(ctx context.Context, msg WhatsAppMessage) error {
	tenant, err := o.Auth.GetTenantByPhone(ctx, msg.From)
	if err != nil {
		return o.sendMessage(msg.From, "Erro ao processar pedido. Tente novamente.")
	}

	orderData, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid order payload")
	}

	items, exists := orderData["items"].([]interface{})
	if !exists {
		return fmt.Errorf("items field not found in order payload")
	}

	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		productIDStr, _ := itemMap["product_id"].(string)
		quantity, _ := itemMap["quantity"].(float64)

		productID, err := uuid.Parse(productIDStr)
		if err != nil {
			continue
		}

		available, err := o.Inventory.CheckStock(ctx, tenant.ID, productID, int(quantity))
		if err != nil || !available {
			return o.sendMessage(msg.From, fmt.Sprintf("Produto %s não disponível no estoque.", productIDStr))
		}

		err = o.Inventory.ReserveStock(ctx, tenant.ID, productID, int(quantity))
		if err != nil {
			return o.sendMessage(msg.From, "Erro ao reservar produto. Tente novamente.")
		}
	}

	return o.sendMessage(msg.From, "Pedido confirmado! Prossiga para o pagamento.")
}

func (o *Orchestrator) handlePayment(ctx context.Context, msg WhatsAppMessage) error {
	tenant, err := o.Auth.GetTenantByPhone(ctx, msg.From)
	if err != nil {
		return o.sendMessage(msg.From, "Erro ao processar pagamento.")
	}

	paymentData, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payment payload")
	}

	amount, _ := paymentData["amount"].(float64)
	method, _ := paymentData["method"].(string)

	result, err := o.Payments.ProcessPayment(ctx, tenant.ID, amount, method)
	if err != nil {
		return o.sendMessage(msg.From, "Falha no pagamento. Tente novamente.")
	}

	if result.Status == "approved" {
		return o.sendMessage(msg.From, fmt.Sprintf("Pagamento aprovado! Referência: %s", result.Reference))
	}

	return o.sendMessage(msg.From, "Pagamento não aprovado. Verifique os dados e tente novamente.")
}

func (o *Orchestrator) handleCatalog(ctx context.Context, msg WhatsAppMessage) error {
	tenant, err := o.Auth.GetTenantByPhone(ctx, msg.From)
	if err != nil {
		return o.sendMessage(msg.From, "Erro ao carregar catálogo.")
	}

	return o.sendCatalog(ctx, tenant.ID, msg.From)
}

func (o *Orchestrator) sendCatalog(ctx context.Context, tenantID uuid.UUID, to string) error {
	catalogMsg := "📱 *Catálogo de Produtos*\n\n"
	catalogMsg += "1. Produto A - R$ 50,00\n"
	catalogMsg += "2. Produto B - R$ 75,00\n"
	catalogMsg += "3. Produto C - R$ 100,00\n\n"
	catalogMsg += "Para fazer um pedido, digite: /pedido [número do produto] [quantidade]"

	return o.sendMessage(to, catalogMsg)
}

func (o *Orchestrator) sendMessage(to, text string) error {
	response := map[string]interface{}{
		"to":   to,
		"type": "text",
		"text": map[string]string{
			"body": text,
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		return err
	}

	err = o.nats.Publish("whatsapp.outbound", data)
	if err != nil {
		log.Printf("Failed to publish message: %v", err)
		return err
	}

	return nil
}