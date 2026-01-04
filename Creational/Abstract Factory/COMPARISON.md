# Factory vs Abstract Factory Pattern - Comparison

This document explains the key differences between the **Factory Pattern** and **Abstract Factory Pattern** using our payment processor and UI component examples.

## Quick Summary

| Aspect | Factory Pattern | Abstract Factory Pattern |
|--------|----------------|-------------------------|
| **Purpose** | Creates ONE type of object | Creates a FAMILY of related objects |
| **Products** | Single product type | Multiple related product types |
| **Focus** | Object creation | Family consistency |
| **Example** | PaymentProcessor | Button + Dialog + Menu |

## Factory Pattern (Payment Processor Example)

### What It Does
Creates **one type of object** with different implementations.

### Structure
```
PaymentProcessorFactory
  ├── createProcessor() → PaymentProcessor
      ├── CreditCardProcessor
      ├── PayPalProcessor
      └── StripeProcessor
```

### Key Characteristics
- ✅ Creates variations of a **single product type** (PaymentProcessor)
- ✅ All products implement the same interface
- ✅ Simple and straightforward
- ✅ Used when you need different implementations of one thing

### Code Example
```typescript
// Factory creates ONE type of object
const processor = PaymentProcessorFactory.createProcessor(PaymentMethod.CREDIT_CARD);
// Returns: A PaymentProcessor (could be CreditCard, PayPal, or Stripe)
```

### When to Use
- You need different implementations of a single concept
- All implementations share the same interface
- Examples: Payment processors, Database connections, Loggers

---

## Abstract Factory Pattern (UI Component Example)

### What It Does
Creates **families of related objects** that work together.

### Structure
```
UIFactory (Abstract Factory)
  ├── createButton() → Button
  ├── createDialog() → Dialog
  └── createMenu() → Menu

MaterialUIFactory
  ├── MaterialButton
  ├── MaterialDialog
  └── MaterialMenu

IOSUIFactory
  ├── IOSButton
  ├── IOSDialog
  └── IOSMenu
```

### Key Characteristics
- ✅ Creates **multiple related product types** (Button, Dialog, Menu)
- ✅ Ensures all products from the same factory are **consistent**
- ✅ Products work together as a cohesive family
- ✅ Used when you need related objects that must match

### Code Example
```typescript
// Abstract Factory creates a FAMILY of related objects
const factory = UIFactoryProvider.getFactory(Theme.MATERIAL);
const button = factory.createButton();  // MaterialButton
const dialog = factory.createDialog(); // MaterialDialog
const menu = factory.createMenu();      // MaterialMenu
// All components have consistent Material Design styling
```

### When to Use
- You need multiple related objects that must work together
- Objects must be consistent (same theme, style, or platform)
- Examples: UI themes, Database suites, Cloud provider services

---

## Visual Comparison

### Factory Pattern Flow
```
Client
  ↓
Factory.createProcessor()
  ↓
Returns: ONE PaymentProcessor
  ├── CreditCardProcessor
  ├── PayPalProcessor
  └── StripeProcessor
```

### Abstract Factory Pattern Flow
```
Client
  ↓
AbstractFactory.getFactory()
  ↓
Returns: UIFactory
  ↓
UIFactory.createButton()  → Button (Material/iOS/Windows)
UIFactory.createDialog()   → Dialog (Material/iOS/Windows)
UIFactory.createMenu()     → Menu (Material/iOS/Windows)
  ↓
All components are consistent with the same theme
```

---

## Real-World Analogy

### Factory Pattern
**Like a car factory that makes different car models:**
- Factory creates: Sedan, SUV, Truck
- All are "cars" but different types
- You choose one type based on your needs

### Abstract Factory Pattern
**Like a furniture store that sells matching sets:**
- Factory creates: Chair + Table + Lamp (all in Modern style)
- OR: Chair + Table + Lamp (all in Classic style)
- All pieces match and work together as a set

---

## Code Comparison

### Factory Pattern (Payment Processor)
```typescript
// One factory method, one product type
class PaymentProcessorFactory {
  static createProcessor(method: PaymentMethod): PaymentProcessor {
    // Returns ONE type: PaymentProcessor
    switch (method) {
      case PaymentMethod.CREDIT_CARD:
        return new CreditCardProcessor();
      case PaymentMethod.PAYPAL:
        return new PayPalProcessor();
    }
  }
}

// Usage: Get ONE processor
const processor = factory.createProcessor(PaymentMethod.CREDIT_CARD);
```

### Abstract Factory Pattern (UI Components)
```typescript
// Multiple factory methods, multiple product types
interface UIFactory {
  createButton(): Button;    // Product type 1
  createDialog(): Dialog;    // Product type 2
  createMenu(): Menu;        // Product type 3
}

// Usage: Get a FAMILY of related components
const factory = new MaterialUIFactory();
const button = factory.createButton();  // MaterialButton
const dialog = factory.createDialog();  // MaterialDialog
const menu = factory.createMenu();      // MaterialMenu
// All are Material Design - they match!
```

---

## Key Takeaways

1. **Factory Pattern**: 
   - One factory method → One product type
   - Different implementations of the same thing
   - Example: Different payment methods

2. **Abstract Factory Pattern**:
   - Multiple factory methods → Multiple product types
   - Related objects that must work together
   - Example: UI components that must match in style

3. **They Can Work Together**:
   - `UIFactoryProvider` (Factory) creates `UIFactory` instances (Abstract Factory)
   - Factory pattern can be used to create Abstract Factories!

---

## When to Choose Which?

### Choose Factory Pattern when:
- ✅ You need different implementations of one concept
- ✅ All implementations share the same interface
- ✅ You only need one object at a time
- ✅ Examples: Payment processors, Loggers, Database connections

### Choose Abstract Factory Pattern when:
- ✅ You need multiple related objects
- ✅ Objects must be consistent (same theme/platform)
- ✅ Objects work together as a family
- ✅ Examples: UI themes, Database suites, Cloud services

---

## Summary Table

| Question | Factory | Abstract Factory |
|----------|---------|------------------|
| How many product types? | One | Multiple (family) |
| What does it create? | Variations of one thing | Related objects that match |
| Main concern? | Object creation | Family consistency |
| Example products | PaymentProcessor | Button + Dialog + Menu |
| Consistency? | Not required | Required (must match) |

Remember: **Factory creates one thing, Abstract Factory creates a matching set!**

