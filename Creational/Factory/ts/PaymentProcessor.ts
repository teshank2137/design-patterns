/**
 * Payment Processor Interface
 * Defines the contract that all payment processors must implement
 */
export interface PaymentProcessor {
  processPayment(amount: number, currency: string): Promise<PaymentResult>;
  refund(transactionId: string, amount: number): Promise<RefundResult>;
  validatePaymentMethod(paymentData: PaymentData): boolean;
}

/**
 * Payment Result Interface
 */
export interface PaymentResult {
  success: boolean;
  transactionId?: string;
  message: string;
  timestamp: Date;
}

/**
 * Refund Result Interface
 */
export interface RefundResult {
  success: boolean;
  refundId?: string;
  message: string;
  timestamp: Date;
}

/**
 * Payment Data Interface
 */
export interface PaymentData {
  cardNumber?: string;
  expiryDate?: string;
  cvv?: string;
  email?: string;
  accountId?: string;
  [key: string]: any;
}

