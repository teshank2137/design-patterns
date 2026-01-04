package main

import (
	"fmt"
	"regexp"
	"time"
)

// PayPalProcessor handles PayPal payments
type PayPalProcessor struct{}

// NewPayPalProcessor creates a new PayPalProcessor instance
func NewPayPalProcessor() *PayPalProcessor {
	return &PayPalProcessor{}
}

// ProcessPayment processes a PayPal payment
func (p *PayPalProcessor) ProcessPayment(amount float64, currency string) (*PaymentResult, error) {
	fmt.Printf("Processing %s %.2f via PayPal...\n", currency, amount)

	// Simulate PayPal API call
	time.Sleep(1200 * time.Millisecond)

	transactionID := fmt.Sprintf("PP-%d-%s", time.Now().Unix(), generateRandomID())

	return &PaymentResult{
		Success:       true,
		TransactionID: transactionID,
		Message:       fmt.Sprintf("PayPal payment of %s %.2f processed successfully", currency, amount),
		Timestamp:     time.Now(),
	}, nil
}

// Refund processes a refund for a PayPal transaction
func (p *PayPalProcessor) Refund(transactionID string, amount float64) (*RefundResult, error) {
	fmt.Printf("Processing PayPal refund for transaction %s...\n", transactionID)

	time.Sleep(1 * time.Second)

	refundID := fmt.Sprintf("PP-REF-%d-%s", time.Now().Unix(), generateRandomID())

	return &RefundResult{
		Success:   true,
		RefundID:  refundID,
		Message:   fmt.Sprintf("PayPal refund of %.2f processed successfully for transaction %s", amount, transactionID),
		Timestamp: time.Now(),
	}, nil
}

// ValidatePaymentMethod validates PayPal payment data
func (p *PayPalProcessor) ValidatePaymentMethod(data PaymentData) bool {
	if data.Email == "" {
		fmt.Println("PayPal validation failed: Email is required")
		return false
	}

	emailValid, _ := regexp.MatchString(`^[^\s@]+@[^\s@]+\.[^\s@]+$`, data.Email)

	if !emailValid {
		fmt.Println("PayPal validation failed: Invalid email format")
		return false
	}

	fmt.Println("PayPal validation passed")
	return true
}

