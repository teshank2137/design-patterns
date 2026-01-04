package main

import "time"

// PaymentProcessor defines the interface that all payment processors must implement
type PaymentProcessor interface {
	ProcessPayment(amount float64, currency string) (*PaymentResult, error)
	Refund(transactionID string, amount float64) (*RefundResult, error)
	ValidatePaymentMethod(data PaymentData) bool
}

// PaymentResult represents the result of a payment transaction
type PaymentResult struct {
	Success       bool
	TransactionID string
	Message       string
	Timestamp     time.Time
}

// RefundResult represents the result of a refund transaction
type RefundResult struct {
	Success   bool
	RefundID  string
	Message   string
	Timestamp time.Time
}

// PaymentData holds payment method specific data
type PaymentData struct {
	CardNumber string
	ExpiryDate string
	CVV        string
	Email      string
	AccountID  string
	// Additional fields can be added as needed
}

// PaymentMethod represents the type of payment method
type PaymentMethod string

const (
	PaymentMethodCreditCard PaymentMethod = "credit_card"
	PaymentMethodPayPal     PaymentMethod = "paypal"
	PaymentMethodStripe     PaymentMethod = "stripe"
)

