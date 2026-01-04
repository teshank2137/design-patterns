package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// CreditCardProcessor handles credit card payments
type CreditCardProcessor struct{}

// NewCreditCardProcessor creates a new CreditCardProcessor instance
func NewCreditCardProcessor() *CreditCardProcessor {
	return &CreditCardProcessor{}
}

// ProcessPayment processes a credit card payment
func (c *CreditCardProcessor) ProcessPayment(amount float64, currency string) (*PaymentResult, error) {
	fmt.Printf("Processing %s %.2f via Credit Card...\n", currency, amount)

	// Simulate API call delay
	time.Sleep(1 * time.Second)

	transactionID := fmt.Sprintf("CC-%d-%s", time.Now().Unix(), generateRandomID())

	return &PaymentResult{
		Success:       true,
		TransactionID: transactionID,
		Message:       fmt.Sprintf("Credit card payment of %s %.2f processed successfully", currency, amount),
		Timestamp:     time.Now(),
	}, nil
}

// Refund processes a refund for a credit card transaction
func (c *CreditCardProcessor) Refund(transactionID string, amount float64) (*RefundResult, error) {
	fmt.Printf("Processing refund for transaction %s...\n", transactionID)

	time.Sleep(800 * time.Millisecond)

	refundID := fmt.Sprintf("REF-%d-%s", time.Now().Unix(), generateRandomID())

	return &RefundResult{
		Success:   true,
		RefundID:  refundID,
		Message:   fmt.Sprintf("Refund of %.2f processed successfully for transaction %s", amount, transactionID),
		Timestamp: time.Now(),
	}, nil
}

// ValidatePaymentMethod validates credit card payment data
func (c *CreditCardProcessor) ValidatePaymentMethod(data PaymentData) bool {
	if data.CardNumber == "" || data.ExpiryDate == "" || data.CVV == "" {
		fmt.Println("Credit card validation failed: Missing required fields")
		return false
	}

	// Remove spaces from card number
	cardNumber := strings.ReplaceAll(data.CardNumber, " ", "")

	// Basic validation
	cardNumberValid, _ := regexp.MatchString(`^\d{13,19}$`, cardNumber)
	expiryValid, _ := regexp.MatchString(`^\d{2}/\d{2}$`, data.ExpiryDate)
	cvvValid, _ := regexp.MatchString(`^\d{3,4}$`, data.CVV)

	if !cardNumberValid || !expiryValid || !cvvValid {
		fmt.Println("Credit card validation failed: Invalid format")
		return false
	}

	fmt.Println("Credit card validation passed")
	return true
}

