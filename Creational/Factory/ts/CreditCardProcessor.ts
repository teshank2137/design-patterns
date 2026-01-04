import { PaymentProcessor, PaymentResult, RefundResult, PaymentData } from './PaymentProcessor';

/**
 * Concrete implementation of PaymentProcessor for Credit Card payments
 */
export class CreditCardProcessor implements PaymentProcessor {
  private readonly processorName = 'CreditCard';

  async processPayment(amount: number, currency: string): Promise<PaymentResult> {
    // Simulate API call to credit card gateway
    console.log(`Processing ${currency} ${amount} via Credit Card...`);
    
    // Simulate processing delay
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    const transactionId = `CC-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
    
    return {
      success: true,
      transactionId,
      message: `Credit card payment of ${currency} ${amount} processed successfully`,
      timestamp: new Date()
    };
  }

  async refund(transactionId: string, amount: number): Promise<RefundResult> {
    console.log(`Processing refund for transaction ${transactionId}...`);
    
    await new Promise(resolve => setTimeout(resolve, 800));
    
    const refundId = `REF-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
    
    return {
      success: true,
      refundId,
      message: `Refund of ${amount} processed successfully for transaction ${transactionId}`,
      timestamp: new Date()
    };
  }

  validatePaymentMethod(paymentData: PaymentData): boolean {
    const { cardNumber, expiryDate, cvv } = paymentData;
    
    if (!cardNumber || !expiryDate || !cvv) {
      console.error('Credit card validation failed: Missing required fields');
      return false;
    }
    
    // Basic validation
    const cardNumberValid = /^\d{13,19}$/.test(cardNumber.replace(/\s/g, ''));
    const expiryValid = /^\d{2}\/\d{2}$/.test(expiryDate);
    const cvvValid = /^\d{3,4}$/.test(cvv);
    
    if (!cardNumberValid || !expiryValid || !cvvValid) {
      console.error('Credit card validation failed: Invalid format');
      return false;
    }
    
    console.log('Credit card validation passed');
    return true;
  }
}

