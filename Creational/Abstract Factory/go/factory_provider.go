package main

import (
	"fmt"
	"strings"
)

// UIFactoryProvider creates the appropriate UI Factory
// This is a simple factory that creates Abstract Factories
// This demonstrates how Factory and Abstract Factory can work together
type UIFactoryProvider struct{}

// NewUIFactoryProvider creates a new factory provider
func NewUIFactoryProvider() *UIFactoryProvider {
	return &UIFactoryProvider{}
}

// GetFactory creates and returns the appropriate UI Factory based on the theme
func (p *UIFactoryProvider) GetFactory(theme Theme) (UIFactory, error) {
	switch theme {
	case ThemeMaterial:
		return NewMaterialUIFactory(), nil
	case ThemeIOS:
		return NewIOSUIFactory(), nil
	case ThemeWindows:
		return NewWindowsUIFactory(), nil
	default:
		return nil, fmt.Errorf("unsupported theme: %s", theme)
	}
}

// GetFactoryFromString creates a factory from string input
// Useful when theme comes from user preferences or API
func (p *UIFactoryProvider) GetFactoryFromString(theme string) (UIFactory, error) {
	normalizedTheme := strings.ToLower(strings.TrimSpace(theme))

	switch normalizedTheme {
	case "material", "material-design", "md":
		return NewMaterialUIFactory(), nil
	case "ios", "apple", "iphone":
		return NewIOSUIFactory(), nil
	case "windows", "fluent", "win":
		return NewWindowsUIFactory(), nil
	default:
		return nil, fmt.Errorf("unsupported theme: %s", theme)
	}
}

// GetSupportedThemes returns all supported themes
func (p *UIFactoryProvider) GetSupportedThemes() []Theme {
	return []Theme{ThemeMaterial, ThemeIOS, ThemeWindows}
}

// Package-level convenience functions
// These use a default provider instance

// GetFactory is a convenience function that creates a factory for a theme
func GetFactory(theme Theme) (UIFactory, error) {
	provider := NewUIFactoryProvider()
	return provider.GetFactory(theme)
}

// GetFactoryFromString is a convenience function that creates a factory from a string
func GetFactoryFromString(theme string) (UIFactory, error) {
	provider := NewUIFactoryProvider()
	return provider.GetFactoryFromString(theme)
}

