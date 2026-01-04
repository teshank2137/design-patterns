package main

import (
	"fmt"
	"strings"
)

// PaymentProcessorFactory creates payment processor instances
// This is the core of the Factory Design Pattern
type PaymentProcessorFactory struct{}

// NewPaymentProcessorFactory creates a new factory instance
func NewPaymentProcessorFactory() *PaymentProcessorFactory {
	return &PaymentProcessorFactory{}
}

// CreateProcessor creates and returns the appropriate PaymentProcessor based on the payment method
// This is the main factory method
func (f *PaymentProcessorFactory) CreateProcessor(method PaymentMethod) (PaymentProcessor, error) {
	switch method {
	case PaymentMethodCreditCard:
		return NewCreditCardProcessor(), nil
	case PaymentMethodPayPal:
		return NewPayPalProcessor(), nil
	case PaymentMethodStripe:
		return NewStripeProcessor(), nil
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", method)
	}
}

// CreateProcessorFromString creates a processor from a string input
// Useful when payment method comes from user input or API
func (f *PaymentProcessorFactory) CreateProcessorFromString(method string) (PaymentProcessor, error) {
	normalizedMethod := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(method, "-", "_"), " ", "_"))

	switch normalizedMethod {
	case "credit_card", "creditcard", "card":
		return NewCreditCardProcessor(), nil
	case "paypal":
		return NewPayPalProcessor(), nil
	case "stripe":
		return NewStripeProcessor(), nil
	default:
		return nil, fmt.Errorf("unsupported payment method: %s", method)
	}
}

// GetSupportedMethods returns a list of all supported payment methods
func (f *PaymentProcessorFactory) GetSupportedMethods() []PaymentMethod {
	return []PaymentMethod{
		PaymentMethodCreditCard,
		PaymentMethodPayPal,
		PaymentMethodStripe,
	}
}

// Helper function: CreateProcessor is a convenience function that uses a default factory
// This is a common Go pattern - providing both instance methods and package-level functions
func CreateProcessor(method PaymentMethod) (PaymentProcessor, error) {
	factory := NewPaymentProcessorFactory()
	return factory.CreateProcessor(method)
}

// Helper function: CreateProcessorFromString is a convenience function
func CreateProcessorFromString(method string) (PaymentProcessor, error) {
	factory := NewPaymentProcessorFactory()
	return factory.CreateProcessorFromString(method)
}
