# Abstract Factory Design Pattern - UI Component Example

This example demonstrates the **Abstract Factory Design Pattern** using a real-world UI component system that creates families of related components for different design systems.

## Overview

The Abstract Factory Pattern provides an interface for creating families of related or dependent objects without specifying their concrete classes. In this example, we create UI components (Button, Dialog, Menu) that are consistent within each design system (Material Design, iOS, Windows).

## Key Difference: Factory vs Abstract Factory

### Factory Pattern
- **Creates ONE type of object** (e.g., different PaymentProcessor implementations)
- Example: `PaymentProcessorFactory.createProcessor()` → returns a PaymentProcessor
- Focus: Creating variations of a single product type

### Abstract Factory Pattern
- **Creates a FAMILY of related objects** (e.g., Button + Dialog + Menu for a theme)
- Example: `UIFactory.createButton()`, `createDialog()`, `createMenu()` → returns related components
- Focus: Ensuring consistency across multiple related product types

## Structure

```
ts/
├── UIComponents.ts              # Abstract interfaces (Button, Dialog, Menu, UIFactory)
├── MaterialComponents.ts        # Material Design implementations
├── IOSComponents.ts             # iOS implementations
├── WindowsComponents.ts           # Windows Fluent Design implementations
├── UIFactoryProvider.ts         # Factory provider (creates Abstract Factories)
├── example.ts                   # Usage examples
└── README.md                    # This file
```

## Key Components

### 1. Abstract Products
- **Button**: Interface for all button implementations
- **Dialog**: Interface for all dialog implementations
- **Menu**: Interface for all menu implementations

### 2. Abstract Factory
- **UIFactory**: Interface that defines methods to create a family of UI components
  - `createButton()`: Creates a button
  - `createDialog()`: Creates a dialog
  - `createMenu()`: Creates a menu

### 3. Concrete Factories
- **MaterialUIFactory**: Creates Material Design components
- **IOSUIFactory**: Creates iOS components
- **WindowsUIFactory**: Creates Windows Fluent Design components

### 4. Concrete Products
Each factory creates a family of products:
- Material: `MaterialButton`, `MaterialDialog`, `MaterialMenu`
- iOS: `IOSButton`, `IOSDialog`, `IOSMenu`
- Windows: `WindowsButton`, `WindowsDialog`, `WindowsMenu`

## Benefits

1. **Consistency**: All components from the same factory share the same design language
2. **Flexibility**: Easy to switch between entire design systems
3. **Extensibility**: Add new themes or components without modifying existing code
4. **Separation of Concerns**: Client code doesn't know about concrete implementations

## Usage

### Basic Usage

```typescript
import { UIFactoryProvider, Theme } from './UIFactoryProvider';

// Get a factory for a specific theme
const factory = UIFactoryProvider.getFactory(Theme.MATERIAL);

// Create a family of related components
const button = factory.createButton();
const dialog = factory.createDialog();
const menu = factory.createMenu();

// All components will have Material Design styling
button.render();
dialog.render();
menu.render();
```

### Creating a Themed Application

```typescript
import { createThemedApplication } from './example';

// Create an application with iOS theme
const app = createThemedApplication('ios');
app.render();
```

### Dynamic Theme Selection

```typescript
// Get factory from user preference or API
const userTheme = getUserPreference(); // e.g., 'material', 'ios', 'windows'
const factory = UIFactoryProvider.getFactoryFromString(userTheme);

// Create consistent UI components
const components = {
  button: factory.createButton(),
  dialog: factory.createDialog(),
  menu: factory.createMenu()
};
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

## Adding a New Theme

To add a new theme (e.g., macOS):

1. Create `MacOSComponents.ts`:
   ```typescript
   export class MacOSButton implements Button { /* ... */ }
   export class MacOSDialog implements Dialog { /* ... */ }
   export class MacOSMenu implements Menu { /* ... */ }
   export class MacOSUIFactory implements UIFactory { /* ... */ }
   ```

2. Add theme to `Theme` enum in `UIFactoryProvider.ts`

3. Add case in `getFactory()` method

That's it! No need to modify existing code.

## Real-World Applications

- **UI Frameworks**: React, Vue, Angular component libraries
- **Cross-Platform Apps**: Different UI for iOS, Android, Web
- **Theme Systems**: Light/Dark mode, Material/iOS/Windows themes
- **Database Abstraction**: Different SQL implementations (MySQL, PostgreSQL, SQLite)
- **Cloud Providers**: AWS, Azure, GCP service abstractions

## Design Pattern Benefits

- ✅ **Open/Closed Principle**: Open for extension (new themes), closed for modification
- ✅ **Dependency Inversion**: Depend on abstractions, not concretions
- ✅ **Single Responsibility**: Each factory creates one family of products
- ✅ **Consistency**: Ensures related objects work together harmoniously

