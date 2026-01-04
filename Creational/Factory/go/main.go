package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("=== Payment Processor Factory Example ===")
	fmt.Println()

	// Example 1: Process payment using Credit Card
	fmt.Println("Example 1: Credit Card Payment")
	fmt.Println("--------------------------------")
	creditCardProcessor, err := CreateProcessor(PaymentMethodCreditCard)
	if err != nil {
		log.Fatal(err)
	}

	creditCardData := PaymentData{
		CardNumber: "4111111111111111",
		ExpiryDate: "12/25",
		CVV:        "123",
	}

	if creditCardProcessor.ValidatePaymentMethod(creditCardData) {
		result, err := creditCardProcessor.ProcessPayment(100.50, "USD")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Result: %s\n", result.Message)
		fmt.Printf("Transaction ID: %s\n\n", result.TransactionID)
	}

	// Example 2: Process payment using PayPal
	fmt.Println("Example 2: PayPal Payment")
	fmt.Println("-------------------------")
	paypalProcessor, err := CreateProcessor(PaymentMethodPayPal)
	if err != nil {
		log.Fatal(err)
	}

	paypalData := PaymentData{
		Email: "customer@example.com",
	}

	if paypalProcessor.ValidatePaymentMethod(paypalData) {
		result, err := paypalProcessor.ProcessPayment(250.00, "EUR")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Result: %s\n", result.Message)
		fmt.Printf("Transaction ID: %s\n\n", result.TransactionID)
	}

	// Example 3: Process payment using Stripe
	fmt.Println("Example 3: Stripe Payment")
	fmt.Println("------------------------")
	stripeProcessor, err := CreateProcessor(PaymentMethodStripe)
	if err != nil {
		log.Fatal(err)
	}

	stripeData := PaymentData{
		AccountID: "acct_1234567890",
	}

	if stripeProcessor.ValidatePaymentMethod(stripeData) {
		result, err := stripeProcessor.ProcessPayment(75.99, "GBP")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Result: %s\n", result.Message)
		fmt.Printf("Transaction ID: %s\n\n", result.TransactionID)
	}

	// Example 4: Using string-based factory method
	fmt.Println("Example 4: Dynamic Payment Method Selection")
	fmt.Println("------------------------------------------")
	methods := []string{"credit_card", "paypal", "stripe"}

	for _, method := range methods {
		processor, err := CreateProcessorFromString(method)
		if err != nil {
			fmt.Printf("Error with %s: %v\n\n", method, err)
			continue
		}

		result, err := processor.ProcessPayment(50.00, "USD")
		if err != nil {
			fmt.Printf("Error processing %s: %v\n\n", method, err)
			continue
		}
		fmt.Printf("%s: %s\n\n", method, result.Message)
	}

	// Example 5: Refund example
	fmt.Println("Example 5: Processing Refund")
	fmt.Println("----------------------------")
	refundProcessor, err := CreateProcessor(PaymentMethodCreditCard)
	if err != nil {
		log.Fatal(err)
	}

	refundResult, err := refundProcessor.Refund("CC-1234567890-abc", 25.50)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Refund Result: %s\n", refundResult.Message)
	fmt.Printf("Refund ID: %s\n\n", refundResult.RefundID)

	// Example 6: Show supported methods
	fmt.Println("Example 6: Supported Payment Methods")
	fmt.Println("------------------------------------")
	factory := NewPaymentProcessorFactory()
	supportedMethods := factory.GetSupportedMethods()
	fmt.Print("Supported methods: ")
	for i, method := range supportedMethods {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(method)
	}
	fmt.Println()

	// Example 7: Using factory instance
	fmt.Println("\nExample 7: Using Factory Instance")
	fmt.Println("----------------------------------")
	factoryInstance := NewPaymentProcessorFactory()
	processor, err := factoryInstance.CreateProcessor(PaymentMethodPayPal)
	if err != nil {
		log.Fatal(err)
	}

	data := PaymentData{Email: "user@example.com"}
	if processor.ValidatePaymentMethod(data) {
		result, err := processor.ProcessPayment(99.99, "USD")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("✅ Payment successful! Transaction ID: %s\n", result.TransactionID)
	}
}

// processUserPayment demonstrates a helper function that uses the factory pattern
// This shows how the factory pattern can be used in real-world scenarios
func processUserPayment(method string, amount float64, currency string, data PaymentData) error {
	processor, err := CreateProcessorFromString(method)
	if err != nil {
		return fmt.Errorf("failed to create processor: %w", err)
	}

	if !processor.ValidatePaymentMethod(data) {
		return fmt.Errorf("payment method validation failed")
	}

	result, err := processor.ProcessPayment(amount, currency)
	if err != nil {
		return fmt.Errorf("payment processing failed: %w", err)
	}

	if result.Success {
		fmt.Printf("✅ Payment successful! Transaction ID: %s\n", result.TransactionID)
	} else {
		fmt.Printf("❌ Payment failed: %s\n", result.Message)
	}

	return nil
}
