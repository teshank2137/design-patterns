import { PaymentProcessor } from './PaymentProcessor';
import { CreditCardProcessor } from './CreditCardProcessor';
import { PayPalProcessor } from './PayPalProcessor';
import { StripeProcessor } from './StripeProcessor';

/**
 * Payment Method Types
 */
export enum PaymentMethod {
  CREDIT_CARD = 'credit_card',
  PAYPAL = 'paypal',
  STRIPE = 'stripe'
}

/**
 * Factory class for creating PaymentProcessor instances
 * This is the core of the Factory Design Pattern
 */
export class PaymentProcessorFactory {
  /**
   * Creates and returns the appropriate PaymentProcessor based on the payment method
   * @param paymentMethod - The type of payment method to use
   * @returns An instance of the corresponding PaymentProcessor
   * @throws Error if the payment method is not supported
   */
  static createProcessor(paymentMethod: PaymentMethod): PaymentProcessor {
    switch (paymentMethod) {
      case PaymentMethod.CREDIT_CARD:
        return new CreditCardProcessor();
      
      case PaymentMethod.PAYPAL:
        return new PayPalProcessor();
      
      case PaymentMethod.STRIPE:
        return new StripeProcessor();
      
      default:
        throw new Error(`Unsupported payment method: ${paymentMethod}`);
    }
  }

  /**
   * Alternative factory method that accepts string input
   * Useful when payment method comes from user input or API
   */
  static createProcessorFromString(method: string): PaymentProcessor {
    const normalizedMethod = method.toLowerCase().replace(/[-\s]/g, '_');
    
    switch (normalizedMethod) {
      case 'credit_card':
      case 'creditcard':
      case 'card':
        return new CreditCardProcessor();
      
      case 'paypal':
        return new PayPalProcessor();
      
      case 'stripe':
        return new StripeProcessor();
      
      default:
        throw new Error(`Unsupported payment method: ${method}`);
    }
  }

  /**
   * Get list of supported payment methods
   */
  static getSupportedMethods(): PaymentMethod[] {
    return Object.values(PaymentMethod);
  }
}

