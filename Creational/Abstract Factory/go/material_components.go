package main

import "fmt"

// MaterialButton implements Button interface for Material Design
type MaterialButton struct {
	clickHandler func()
	label        string
}

// NewMaterialButton creates a new Material Design button
func NewMaterialButton(label string) *MaterialButton {
	if label == "" {
		label = "Button"
	}
	return &MaterialButton{label: label}
}

// Render renders the Material Design button
func (m *MaterialButton) Render() {
	fmt.Printf("[Material] Rendering button: %s\n", m.label)
	fmt.Printf("  Style: Elevated, Ripple effect, %s\n", m.GetStyle())
}

// OnClick attaches a click handler
func (m *MaterialButton) OnClick(handler func()) {
	m.clickHandler = handler
	fmt.Println("[Material] Button click handler attached")
}

// GetStyle returns the button style description
func (m *MaterialButton) GetStyle() string {
	return "Material Design - Flat/Elevated with Ripple"
}

// MaterialDialog implements Dialog interface for Material Design
type MaterialDialog struct {
	title  string
	isOpen bool
}

// NewMaterialDialog creates a new Material Design dialog
func NewMaterialDialog() *MaterialDialog {
	return &MaterialDialog{title: "Dialog"}
}

// Render renders the Material Design dialog
func (m *MaterialDialog) Render() {
	fmt.Printf("[Material] Rendering dialog: %s\n", m.title)
	fmt.Printf("  Style: Modal overlay, Backdrop blur, %s\n", m.GetStyle())
}

// Show displays the dialog
func (m *MaterialDialog) Show() {
	m.isOpen = true
	fmt.Printf("[Material] Dialog \"%s\" is now visible\n", m.title)
}

// Close hides the dialog
func (m *MaterialDialog) Close() {
	m.isOpen = false
	fmt.Printf("[Material] Dialog \"%s\" closed\n", m.title)
}

// SetTitle sets the dialog title
func (m *MaterialDialog) SetTitle(title string) {
	m.title = title
}

// GetStyle returns the dialog style description
func (m *MaterialDialog) GetStyle() string {
	return "Material Design - Card-based with Elevation"
}

// MaterialMenu implements Menu interface for Material Design
type MaterialMenu struct {
	items []menuItem
}

type menuItem struct {
	label  string
	action func()
}

// NewMaterialMenu creates a new Material Design menu
func NewMaterialMenu() *MaterialMenu {
	return &MaterialMenu{items: make([]menuItem, 0)}
}

// Render renders the Material Design menu
func (m *MaterialMenu) Render() {
	fmt.Printf("[Material] Rendering menu with %d items\n", len(m.items))
	fmt.Printf("  Style: Dropdown, Paper elevation, %s\n", m.GetStyle())
	for i, item := range m.items {
		fmt.Printf("    %d. %s\n", i+1, item.label)
	}
}

// AddItem adds an item to the menu
func (m *MaterialMenu) AddItem(label string, action func()) {
	m.items = append(m.items, menuItem{label: label, action: action})
	fmt.Printf("[Material] Added menu item: %s\n", label)
}

// GetStyle returns the menu style description
func (m *MaterialMenu) GetStyle() string {
	return "Material Design - Paper menu with Dividers"
}

// MaterialUIFactory creates a family of Material Design UI components
type MaterialUIFactory struct{}

// NewMaterialUIFactory creates a new Material Design factory
func NewMaterialUIFactory() *MaterialUIFactory {
	return &MaterialUIFactory{}
}

// CreateButton creates a Material Design button
func (m *MaterialUIFactory) CreateButton() Button {
	return NewMaterialButton("")
}

// CreateDialog creates a Material Design dialog
func (m *MaterialUIFactory) CreateDialog() Dialog {
	return NewMaterialDialog()
}

// CreateMenu creates a Material Design menu
func (m *MaterialUIFactory) CreateMenu() Menu {
	return NewMaterialMenu()
}

// GetThemeName returns the theme name
func (m *MaterialUIFactory) GetThemeName() string {
	return "Material Design"
}

