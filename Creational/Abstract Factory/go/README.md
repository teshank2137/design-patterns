# Abstract Factory Design Pattern - UI Component Example (Go)

This example demonstrates the **Abstract Factory Design Pattern** in Go using a real-world UI component system that creates families of related components for different design systems.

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
go/
├── ui_components.go          # Abstract interfaces (Button, Dialog, Menu, UIFactory)
├── material_components.go    # Material Design implementations
├── ios_components.go         # iOS implementations
├── windows_components.go     # Windows Fluent Design implementations
├── factory_provider.go       # Factory provider (creates Abstract Factories)
├── main.go                   # Usage examples
├── go.mod                    # Go module file
└── README.md                 # This file
```

## Key Components

### 1. Abstract Products (Interfaces)
- **Button**: Interface for all button implementations
- **Dialog**: Interface for all dialog implementations
- **Menu**: Interface for all menu implementations

### 2. Abstract Factory (Interface)
- **UIFactory**: Interface that defines methods to create a family of UI components
  - `CreateButton()`: Creates a button
  - `CreateDialog()`: Creates a dialog
  - `CreateMenu()`: Creates a menu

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

```go
import "abstract-factory-example"

// Get a factory for a specific theme
factory, err := GetFactory(ThemeMaterial)
if err != nil {
    log.Fatal(err)
}

// Create a family of related components
button := factory.CreateButton()
dialog := factory.CreateDialog()
menu := factory.CreateMenu()

// All components will have Material Design styling
button.Render()
dialog.Render()
menu.Render()
```

### Creating a Themed Application

```go
// Create an application with iOS theme
app, err := createThemedApplication("ios")
if err != nil {
    log.Fatal(err)
}
app.Render()
```

### Dynamic Theme Selection

```go
// Get factory from user preference or API
userTheme := getUserPreference() // e.g., "material", "ios", "windows"
factory, err := GetFactoryFromString(userTheme)
if err != nil {
    log.Fatal(err)
}

// Create consistent UI components
components := struct {
    button Button
    dialog Dialog
    menu   Menu
}{
    button: factory.CreateButton(),
    dialog: factory.CreateDialog(),
    menu:   factory.CreateMenu(),
}
```

## Running the Example

```bash
# Navigate to the go directory
cd go

# Run the example
go run .

# Or build and run
go build -o abstract-factory-example
./abstract-factory-example
```

## Adding a New Theme

To add a new theme (e.g., macOS):

1. Create `macos_components.go`:
   ```go
   type MacOSButton struct { /* ... */ }
   func (m *MacOSButton) Render() { /* ... */ }
   // ... implement Button interface

   type MacOSUIFactory struct { /* ... */ }
   func (m *MacOSUIFactory) CreateButton() Button { /* ... */ }
   // ... implement UIFactory interface
   ```

2. Add theme constant in `ui_components.go`:
   ```go
   const (
       // ... existing themes
       ThemeMacOS Theme = "macos"
   )
   ```

3. Add case in `factory_provider.go`'s `GetFactory()` method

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

## Go-Specific Features

- **Implicit Interfaces**: Go's implicit interface satisfaction makes the pattern elegant
- **Error Handling**: Uses Go's idiomatic error handling
- **Package Functions**: Provides both instance methods and convenience functions
- **Struct Embedding**: Could be used for shared functionality (not shown in this example)

