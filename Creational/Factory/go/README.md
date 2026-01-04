# Factory Design Pattern - Payment Processor Example (Go)

This example demonstrates the **Factory Design Pattern** in Go using a real-world payment processing system.

## Overview

The Factory Design Pattern provides an interface for creating objects without specifying their exact types. In this Go implementation, we use interfaces and factory functions to create different payment processors (Credit Card, PayPal, Stripe) based on the payment method selected.

## Structure

```
go/
├── payment_processor.go      # Interface and data structures
├── credit_card_processor.go  # Concrete implementation for credit cards
├── paypal_processor.go       # Concrete implementation for PayPal
├── stripe_processor.go       # Concrete implementation for Stripe
├── factory.go                # Factory implementation (core of the pattern)
├── utils.go                  # Utility functions
├── main.go                   # Usage examples
├── go.mod                    # Go module file
└── README.md                 # This file
```

## Key Components

### 1. PaymentProcessor Interface
Defines the contract that all payment processors must implement:
- `ProcessPayment()` - Process a payment
- `Refund()` - Process a refund
- `ValidatePaymentMethod()` - Validate payment data

### 2. Concrete Implementations
- **CreditCardProcessor**: Handles credit/debit card payments
- **PayPalProcessor**: Handles PayPal payments
- **StripeProcessor**: Handles Stripe payments

### 3. PaymentProcessorFactory
The factory struct that creates the appropriate processor based on the payment method type. This is the core of the Factory pattern.

## Go-Specific Features

- **Interfaces**: Go's implicit interface satisfaction makes the pattern elegant
- **Error Handling**: Uses Go's idiomatic error handling
- **Package-Level Functions**: Provides both instance methods and convenience functions
- **No Classes**: Uses structs and methods instead of classes

## Usage

### Basic Usage

```go
import "factory-pattern-example"

// Create a processor using the convenience function
processor, err := CreateProcessor(PaymentMethodCreditCard)
if err != nil {
    log.Fatal(err)
}

// Process a payment
result, err := processor.ProcessPayment(100.00, "USD")
```

### Using Factory Instance

```go
factory := NewPaymentProcessorFactory()
processor, err := factory.CreateProcessor(PaymentMethodPayPal)
if err != nil {
    log.Fatal(err)
}
```

### Dynamic Method Selection

```go
// Create processor from string (useful for user input or API)
processor, err := CreateProcessorFromString("paypal")
if err != nil {
    log.Fatal(err)
}

// Validate and process
data := PaymentData{Email: "user@example.com"}
if processor.ValidatePaymentMethod(data) {
    result, err := processor.ProcessPayment(50.00, "EUR")
    // Handle result
}
```

## Running the Example

```bash
# Navigate to the go directory
cd go

# Run the example
go run .

# Or build and run
go build -o factory-example
./factory-example
```

## Adding a New Payment Method

To add a new payment method (e.g., Apple Pay):

1. Create a new file `apple_pay_processor.go`:
   ```go
   type ApplePayProcessor struct{}

   func NewApplePayProcessor() *ApplePayProcessor {
       return &ApplePayProcessor{}
   }

   func (a *ApplePayProcessor) ProcessPayment(amount float64, currency string) (*PaymentResult, error) {
       // Implementation
   }

   func (a *ApplePayProcessor) Refund(transactionID string, amount float64) (*RefundResult, error) {
       // Implementation
   }

   func (a *ApplePayProcessor) ValidatePaymentMethod(data PaymentData) bool {
       // Implementation
   }
   ```

2. Add the new method constant in `payment_processor.go`:
   ```go
   const (
       // ... existing methods
       PaymentMethodApplePay PaymentMethod = "apple_pay"
   )
   ```

3. Add a case in `factory.go`'s `CreateProcessor()` method:
   ```go
   case PaymentMethodApplePay:
       return NewApplePayProcessor(), nil
   ```

That's it! No need to modify existing code.

## Design Pattern Benefits Demonstrated

- ✅ **Open/Closed Principle**: Open for extension, closed for modification
- ✅ **Dependency Inversion**: Depend on abstractions (interface), not concretions
- ✅ **Single Responsibility**: Each struct has one reason to change
- ✅ **Code Reusability**: Common interface allows polymorphic usage
- ✅ **Go Idioms**: Uses Go's implicit interfaces and error handling patterns

## Differences from TypeScript Version

- Uses structs and methods instead of classes
- Implicit interface satisfaction (no explicit `implements` keyword)
- Idiomatic error handling with `error` return values
- Package-level convenience functions alongside factory struct
- No generics needed (Go 1.18+ could use generics, but interfaces are more idiomatic here)

