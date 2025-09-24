package domain

import "fmt"

type DomainError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NewDomainError(code, message string) DomainError {
	return DomainError{Code: code, Message: message}
}

var (
	ErrSaleNotFound     = NewDomainError("sale_not_found", "Sale not found")
	ErrPaymentNotFound  = NewDomainError("payment_not_found", "Payment not found")
	ErrCashierNotFound  = NewDomainError("cashier_not_found", "Cashier not found")
	ErrInvalidSaleStatus = NewDomainError("invalid_sale_status", "Invalid sale status")
	ErrInvalidPaymentStatus = NewDomainError("invalid_payment_status", "Invalid payment status")
)