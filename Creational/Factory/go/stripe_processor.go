package main

import (
	"fmt"
	"regexp"
	"time"
)

// StripeProcessor handles Stripe payments
type StripeProcessor struct{}

// NewStripeProcessor creates a new StripeProcessor instance
func NewStripeProcessor() *StripeProcessor {
	return &StripeProcessor{}
}

// ProcessPayment processes a Stripe payment
func (s *StripeProcessor) ProcessPayment(amount float64, currency string) (*PaymentResult, error) {
	fmt.Printf("Processing %s %.2f via Stripe...\n", currency, amount)

	// Simulate Stripe API call
	time.Sleep(900 * time.Millisecond)

	transactionID := fmt.Sprintf("STR-%d-%s", time.Now().Unix(), generateRandomID())

	return &PaymentResult{
		Success:       true,
		TransactionID: transactionID,
		Message:       fmt.Sprintf("Stripe payment of %s %.2f processed successfully", currency, amount),
		Timestamp:     time.Now(),
	}, nil
}

// Refund processes a refund for a Stripe transaction
func (s *StripeProcessor) Refund(transactionID string, amount float64) (*RefundResult, error) {
	fmt.Printf("Processing Stripe refund for transaction %s...\n", transactionID)

	time.Sleep(750 * time.Millisecond)

	refundID := fmt.Sprintf("STR-REF-%d-%s", time.Now().Unix(), generateRandomID())

	return &RefundResult{
		Success:   true,
		RefundID:  refundID,
		Message:   fmt.Sprintf("Stripe refund of %.2f processed successfully for transaction %s", amount, transactionID),
		Timestamp: time.Now(),
	}, nil
}

// ValidatePaymentMethod validates Stripe payment data
func (s *StripeProcessor) ValidatePaymentMethod(data PaymentData) bool {
	// Stripe can work with either account ID or email
	if data.AccountID == "" && data.Email == "" {
		fmt.Println("Stripe validation failed: Account ID or email is required")
		return false
	}

	if data.Email != "" {
		emailValid, _ := regexp.MatchString(`^[^\s@]+@[^\s@]+\.[^\s@]+$`, data.Email)
		if !emailValid {
			fmt.Println("Stripe validation failed: Invalid email format")
			return false
		}
	}

	if data.AccountID != "" && len(data.AccountID) < 3 {
		fmt.Println("Stripe validation failed: Invalid account ID")
		return false
	}

	fmt.Println("Stripe validation passed")
	return true
}

