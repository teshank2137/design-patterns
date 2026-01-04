import { PaymentProcessor, PaymentResult, RefundResult, PaymentData } from './PaymentProcessor';

/**
 * Concrete implementation of PaymentProcessor for PayPal payments
 */
export class PayPalProcessor implements PaymentProcessor {
  private readonly processorName = 'PayPal';

  async processPayment(amount: number, currency: string): Promise<PaymentResult> {
    console.log(`Processing ${currency} ${amount} via PayPal...`);
    
    // Simulate PayPal API call
    await new Promise(resolve => setTimeout(resolve, 1200));
    
    const transactionId = `PP-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
    
    return {
      success: true,
      transactionId,
      message: `PayPal payment of ${currency} ${amount} processed successfully`,
      timestamp: new Date()
    };
  }

  async refund(transactionId: string, amount: number): Promise<RefundResult> {
    console.log(`Processing PayPal refund for transaction ${transactionId}...`);
    
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    const refundId = `PP-REF-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
    
    return {
      success: true,
      refundId,
      message: `PayPal refund of ${amount} processed successfully for transaction ${transactionId}`,
      timestamp: new Date()
    };
  }

  validatePaymentMethod(paymentData: PaymentData): boolean {
    const { email } = paymentData;
    
    if (!email) {
      console.error('PayPal validation failed: Email is required');
      return false;
    }
    
    const emailValid = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
    
    if (!emailValid) {
      console.error('PayPal validation failed: Invalid email format');
      return false;
    }
    
    console.log('PayPal validation passed');
    return true;
  }
}

