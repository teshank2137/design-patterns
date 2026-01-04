package main

/**
 * Abstract Factory Pattern - UI Components
 * 
 * This file defines the interfaces (abstract products and abstract factory)
 * that all concrete implementations must satisfy.
 */

// Button is the interface for all button implementations
type Button interface {
	Render()
	OnClick(handler func())
	GetStyle() string
}

// Dialog is the interface for all dialog implementations
type Dialog interface {
	Render()
	Show()
	Close()
	SetTitle(title string)
	GetStyle() string
}

// Menu is the interface for all menu implementations
type Menu interface {
	Render()
	AddItem(label string, action func())
	GetStyle() string
}

// UIFactory is the abstract factory interface
// It creates a family of related UI components
// All components from the same factory will have consistent styling
type UIFactory interface {
	CreateButton() Button
	CreateDialog() Dialog
	CreateMenu() Menu
	GetThemeName() string
}

// Theme represents the design system theme
type Theme string

const (
	ThemeMaterial Theme = "material"
	ThemeIOS      Theme = "ios"
	ThemeWindows  Theme = "windows"
)

