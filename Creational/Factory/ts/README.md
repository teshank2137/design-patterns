# Factory Design Pattern - Payment Processor Example

This example demonstrates the **Factory Design Pattern** using a real-world payment processing system.

## Overview

The Factory Design Pattern provides an interface for creating objects without specifying their exact classes. In this example, we use it to create different payment processors (Credit Card, PayPal, Stripe) based on the payment method selected.

## Structure

```
ts/
├── PaymentProcessor.ts              # Interface defining the contract
├── CreditCardProcessor.ts           # Concrete implementation for credit cards
├── PayPalProcessor.ts               # Concrete implementation for PayPal
├── StripeProcessor.ts               # Concrete implementation for Stripe
├── PaymentProcessorFactory.ts       # Factory class (core of the pattern)
├── example.ts                       # Usage examples
└── README.md                        # This file
```

## Key Components

### 1. PaymentProcessor Interface
Defines the contract that all payment processors must implement:
- `processPayment()` - Process a payment
- `refund()` - Process a refund
- `validatePaymentMethod()` - Validate payment data

### 2. Concrete Implementations
- **CreditCardProcessor**: Handles credit/debit card payments
- **PayPalProcessor**: Handles PayPal payments
- **StripeProcessor**: Handles Stripe payments

### 3. PaymentProcessorFactory
The factory class that creates the appropriate processor based on the payment method type. This is the core of the Factory pattern.

## Benefits of Using Factory Pattern Here

1. **Decoupling**: Client code doesn't need to know about concrete payment processor classes
2. **Extensibility**: Easy to add new payment methods without modifying existing code
3. **Single Responsibility**: Factory handles object creation logic
4. **Type Safety**: TypeScript ensures type safety throughout

## Usage

### Basic Usage

```typescript
import { PaymentProcessorFactory, PaymentMethod } from './PaymentProcessorFactory';

// Create a processor using enum
const processor = PaymentProcessorFactory.createProcessor(PaymentMethod.CREDIT_CARD);

// Process a payment
const result = await processor.processPayment(100.00, 'USD');
```

### Dynamic Method Selection

```typescript
// Create processor from string (useful for user input or API)
const processor = PaymentProcessorFactory.createProcessorFromString('paypal');

// Validate and process
const paymentData = { email: 'user@example.com' };
if (processor.validatePaymentMethod(paymentData)) {
  const result = await processor.processPayment(50.00, 'EUR');
}
```

## Running the Example

```bash
# Compile TypeScript
tsc

# Run the example
node example.js
```

Or using ts-node:

```bash
ts-node example.ts
```

## Adding a New Payment Method

To add a new payment method (e.g., Apple Pay):

1. Create a new class implementing `PaymentProcessor`:
   ```typescript
   export class ApplePayProcessor implements PaymentProcessor {
     // Implement required methods
   }
   ```

2. Add the new method to the `PaymentMethod` enum in `PaymentProcessorFactory.ts`

3. Add a case in the factory's `createProcessor()` method

That's it! No need to modify existing code.

## Design Pattern Benefits Demonstrated

- ✅ **Open/Closed Principle**: Open for extension, closed for modification
- ✅ **Dependency Inversion**: Depend on abstractions (interface), not concretions
- ✅ **Single Responsibility**: Each class has one reason to change
- ✅ **Code Reusability**: Common interface allows polymorphic usage

