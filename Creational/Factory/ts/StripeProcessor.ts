import { PaymentProcessor, PaymentResult, RefundResult, PaymentData } from './PaymentProcessor';

/**
 * Concrete implementation of PaymentProcessor for Stripe payments
 */
export class StripeProcessor implements PaymentProcessor {
  private readonly processorName = 'Stripe';

  async processPayment(amount: number, currency: string): Promise<PaymentResult> {
    console.log(`Processing ${currency} ${amount} via Stripe...`);
    
    // Simulate Stripe API call
    await new Promise(resolve => setTimeout(resolve, 900));
    
    const transactionId = `STR-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
    
    return {
      success: true,
      transactionId,
      message: `Stripe payment of ${currency} ${amount} processed successfully`,
      timestamp: new Date()
    };
  }

  async refund(transactionId: string, amount: number): Promise<RefundResult> {
    console.log(`Processing Stripe refund for transaction ${transactionId}...`);
    
    await new Promise(resolve => setTimeout(resolve, 750));
    
    const refundId = `STR-REF-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
    
    return {
      success: true,
      refundId,
      message: `Stripe refund of ${amount} processed successfully for transaction ${transactionId}`,
      timestamp: new Date()
    };
  }

  validatePaymentMethod(paymentData: PaymentData): boolean {
    const { accountId, email } = paymentData;
    
    // Stripe can work with either account ID or email
    if (!accountId && !email) {
      console.error('Stripe validation failed: Account ID or email is required');
      return false;
    }
    
    if (email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
      console.error('Stripe validation failed: Invalid email format');
      return false;
    }
    
    if (accountId && accountId.length < 3) {
      console.error('Stripe validation failed: Invalid account ID');
      return false;
    }
    
    console.log('Stripe validation passed');
    return true;
  }
}

