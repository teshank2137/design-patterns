package main

import (
	"fmt"
	"log"
)

// Application represents an application that uses the Abstract Factory
// This demonstrates how client code uses the factory to create
// a complete UI with consistent theming
type Application struct {
	factory UIFactory
	button  Button
	dialog  Dialog
	menu    Menu
}

// NewApplication creates a new application with the given UI factory
func NewApplication(factory UIFactory) *Application {
	app := &Application{factory: factory}
	app.initializeUI()
	return app
}

// initializeUI creates a family of related components
// All components will have consistent styling
func (a *Application) initializeUI() {
	fmt.Printf("\n=== Initializing %s Application ===\n", a.factory.GetThemeName())
	a.button = a.factory.CreateButton()
	a.dialog = a.factory.CreateDialog()
	a.menu = a.factory.CreateMenu()
}

// Render renders all UI components
func (a *Application) Render() {
	fmt.Println("\n--- Rendering UI Components ---")
	a.button.Render()
	a.dialog.Render()
	a.menu.Render()
}

// SetupInteractions sets up component interactions
func (a *Application) SetupInteractions() {
	fmt.Println("\n--- Setting up Interactions ---")
	a.button.OnClick(func() {
		fmt.Println("Button clicked!")
		a.dialog.Show()
	})

	a.menu.AddItem("Save", func() {
		fmt.Println("Saving...")
	})
	a.menu.AddItem("Open", func() {
		fmt.Println("Opening...")
	})
	a.menu.AddItem("Exit", func() {
		fmt.Println("Exiting...")
	})
}

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║     ABSTRACT FACTORY PATTERN - UI Component Example      ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")

	// Example 1: Material Design Application
	fmt.Println("\n\n📱 EXAMPLE 1: Material Design Application")
	fmt.Println("═══════════════════════════════════════════════════════════")
	materialFactory, err := GetFactory(ThemeMaterial)
	if err != nil {
		log.Fatal(err)
	}
	materialApp := NewApplication(materialFactory)
	materialApp.SetupInteractions()
	materialApp.Render()

	// Example 2: iOS Application
	fmt.Println("\n\n📱 EXAMPLE 2: iOS Application")
	fmt.Println("═══════════════════════════════════════════════════════════")
	iosFactory, err := GetFactory(ThemeIOS)
	if err != nil {
		log.Fatal(err)
	}
	iosApp := NewApplication(iosFactory)
	iosApp.SetupInteractions()
	iosApp.Render()

	// Example 3: Windows Application
	fmt.Println("\n\n📱 EXAMPLE 3: Windows Fluent Design Application")
	fmt.Println("═══════════════════════════════════════════════════════════")
	windowsFactory, err := GetFactory(ThemeWindows)
	if err != nil {
		log.Fatal(err)
	}
	windowsApp := NewApplication(windowsFactory)
	windowsApp.SetupInteractions()
	windowsApp.Render()

	// Example 4: Dynamic theme selection
	fmt.Println("\n\n📱 EXAMPLE 4: Dynamic Theme Selection")
	fmt.Println("═══════════════════════════════════════════════════════════")
	themes := []string{"material", "ios", "windows"}

	for _, theme := range themes {
		factory, err := GetFactoryFromString(theme)
		if err != nil {
			fmt.Printf("Error with theme %s: %v\n\n", theme, err)
			continue
		}

		fmt.Printf("\nCreating %s components:\n", factory.GetThemeName())

		button := factory.CreateButton()
		dialog := factory.CreateDialog()
		menu := factory.CreateMenu()

		button.Render()
		dialog.SetTitle("Dynamic Dialog")
		dialog.Render()
		menu.AddItem("Item 1", func() {})
		menu.Render()
	}

	// Example 5: Demonstrating consistency
	fmt.Println("\n\n📱 EXAMPLE 5: Component Consistency")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("All components from the same factory share the same design language:")

	factory, err := GetFactory(ThemeMaterial)
	if err != nil {
		log.Fatal(err)
	}

	components := struct {
		button Button
		dialog Dialog
		menu   Menu
	}{
		button: factory.CreateButton(),
		dialog: factory.CreateDialog(),
		menu:   factory.CreateMenu(),
	}

	fmt.Printf("\nButton style: %s\n", components.button.GetStyle())
	fmt.Printf("Dialog style: %s\n", components.dialog.GetStyle())
	fmt.Printf("Menu style: %s\n", components.menu.GetStyle())
	fmt.Println("\n✅ All components are consistent with Material Design!")

	// Example 6: Comparison with Factory Pattern
	fmt.Println("\n\n📱 EXAMPLE 6: Factory vs Abstract Factory")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("FACTORY PATTERN:")
	fmt.Println("  - Creates ONE type of object (e.g., PaymentProcessor)")
	fmt.Println("  - Example: PaymentProcessorFactory.createProcessor()")
	fmt.Println("  - Returns: A single PaymentProcessor instance")
	fmt.Println()
	fmt.Println("ABSTRACT FACTORY PATTERN:")
	fmt.Println("  - Creates a FAMILY of related objects (Button + Dialog + Menu)")
	fmt.Println("  - Example: UIFactory.createButton(), createDialog(), createMenu()")
	fmt.Println("  - Returns: Multiple related components that work together")
	fmt.Println("  - Ensures: All components have consistent styling")
}

// createThemedApplication is a helper function that creates a themed application
// This shows how the Abstract Factory pattern is used in practice
func createThemedApplication(theme string) (*Application, error) {
	factory, err := GetFactoryFromString(theme)
	if err != nil {
		return nil, err
	}
	return NewApplication(factory), nil
}
