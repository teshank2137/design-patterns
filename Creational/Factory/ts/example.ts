import { PaymentProcessorFactory, PaymentMethod } from './PaymentProcessorFactory';
import { PaymentProcessor } from './PaymentProcessor';

/**
 * Example usage of the Factory Design Pattern
 * Demonstrates how to use the PaymentProcessorFactory to create
 * different payment processors without knowing their concrete implementations
 */

async function processPaymentExample() {
  console.log('=== Payment Processor Factory Example ===\n');

  // Example 1: Process payment using Credit Card
  console.log('Example 1: Credit Card Payment');
  console.log('--------------------------------');
  const creditCardProcessor = PaymentProcessorFactory.createProcessor(PaymentMethod.CREDIT_CARD);
  
  const creditCardData = {
    cardNumber: '4111111111111111',
    expiryDate: '12/25',
    cvv: '123'
  };
  
  if (creditCardProcessor.validatePaymentMethod(creditCardData)) {
    const result = await creditCardProcessor.processPayment(100.50, 'USD');
    console.log(`Result: ${result.message}`);
    console.log(`Transaction ID: ${result.transactionId}\n`);
  }

  // Example 2: Process payment using PayPal
  console.log('Example 2: PayPal Payment');
  console.log('-------------------------');
  const paypalProcessor = PaymentProcessorFactory.createProcessor(PaymentMethod.PAYPAL);
  
  const paypalData = {
    email: 'customer@example.com'
  };
  
  if (paypalProcessor.validatePaymentMethod(paypalData)) {
    const result = await paypalProcessor.processPayment(250.00, 'EUR');
    console.log(`Result: ${result.message}`);
    console.log(`Transaction ID: ${result.transactionId}\n`);
  }

  // Example 3: Process payment using Stripe
  console.log('Example 3: Stripe Payment');
  console.log('------------------------');
  const stripeProcessor = PaymentProcessorFactory.createProcessor(PaymentMethod.STRIPE);
  
  const stripeData = {
    accountId: 'acct_1234567890'
  };
  
  if (stripeProcessor.validatePaymentMethod(stripeData)) {
    const result = await stripeProcessor.processPayment(75.99, 'GBP');
    console.log(`Result: ${result.message}`);
    console.log(`Transaction ID: ${result.transactionId}\n`);
  }

  // Example 4: Using string-based factory method
  console.log('Example 4: Dynamic Payment Method Selection');
  console.log('------------------------------------------');
  const methods = ['credit_card', 'paypal', 'stripe'];
  
  for (const method of methods) {
    try {
      const processor = PaymentProcessorFactory.createProcessorFromString(method);
      const result = await processor.processPayment(50.00, 'USD');
      console.log(`${method}: ${result.message}\n`);
    } catch (error) {
      console.error(`Error with ${method}: ${error instanceof Error ? error.message : 'Unknown error'}\n`);
    }
  }

  // Example 5: Refund example
  console.log('Example 5: Processing Refund');
  console.log('----------------------------');
  const refundProcessor = PaymentProcessorFactory.createProcessor(PaymentMethod.CREDIT_CARD);
  const refundResult = await refundProcessor.refund('CC-1234567890-abc', 25.50);
  console.log(`Refund Result: ${refundResult.message}`);
  console.log(`Refund ID: ${refundResult.refundId}\n`);

  // Example 6: Show supported methods
  console.log('Example 6: Supported Payment Methods');
  console.log('------------------------------------');
  const supportedMethods = PaymentProcessorFactory.getSupportedMethods();
  console.log('Supported methods:', supportedMethods.join(', '));
}

/**
 * Helper function to process payment based on user selection
 * This demonstrates the flexibility of the Factory pattern
 */
export async function processUserPayment(
  paymentMethod: string,
  amount: number,
  currency: string,
  paymentData: Record<string, any>
): Promise<void> {
  try {
    // Factory creates the appropriate processor without exposing implementation details
    const processor: PaymentProcessor = PaymentProcessorFactory.createProcessorFromString(paymentMethod);
    
    // Validate payment method
    if (!processor.validatePaymentMethod(paymentData)) {
      throw new Error('Payment method validation failed');
    }
    
    // Process payment
    const result = await processor.processPayment(amount, currency);
    
    if (result.success) {
      console.log(`✅ Payment successful! Transaction ID: ${result.transactionId}`);
    } else {
      console.error(`❌ Payment failed: ${result.message}`);
    }
  } catch (error) {
    console.error(`❌ Error processing payment: ${error instanceof Error ? error.message : 'Unknown error'}`);
  }
}

// Run the example if this file is executed directly
// This works with both CommonJS and when using ts-node
if (typeof require !== 'undefined' && require.main === module) {
  processPaymentExample().catch(console.error);
}

