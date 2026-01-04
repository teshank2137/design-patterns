package main

import "fmt"

// WindowsButton implements Button interface for Windows Fluent Design
type WindowsButton struct {
	clickHandler func()
	label        string
}

// NewWindowsButton creates a new Windows button
func NewWindowsButton(label string) *WindowsButton {
	if label == "" {
		label = "Button"
	}
	return &WindowsButton{label: label}
}

// Render renders the Windows button
func (w *WindowsButton) Render() {
	fmt.Printf("[Windows] Rendering button: %s\n", w.label)
	fmt.Printf("  Style: Fluent design, Acrylic effect, %s\n", w.GetStyle())
}

// OnClick attaches a click handler
func (w *WindowsButton) OnClick(handler func()) {
	w.clickHandler = handler
	fmt.Println("[Windows] Button click handler attached")
}

// GetStyle returns the button style description
func (w *WindowsButton) GetStyle() string {
	return "Windows - Fluent Design with Acrylic"
}

// WindowsDialog implements Dialog interface for Windows Fluent Design
type WindowsDialog struct {
	title  string
	isOpen bool
}

// NewWindowsDialog creates a new Windows dialog
func NewWindowsDialog() *WindowsDialog {
	return &WindowsDialog{title: "Dialog"}
}

// Render renders the Windows dialog
func (w *WindowsDialog) Render() {
	fmt.Printf("[Windows] Rendering dialog: %s\n", w.title)
	fmt.Printf("  Style: Content dialog, Backdrop, %s\n", w.GetStyle())
}

// Show displays the dialog
func (w *WindowsDialog) Show() {
	w.isOpen = true
	fmt.Printf("[Windows] Content dialog \"%s\" is now visible\n", w.title)
}

// Close hides the dialog
func (w *WindowsDialog) Close() {
	w.isOpen = false
	fmt.Printf("[Windows] Content dialog \"%s\" closed\n", w.title)
}

// SetTitle sets the dialog title
func (w *WindowsDialog) SetTitle(title string) {
	w.title = title
}

// GetStyle returns the dialog style description
func (w *WindowsDialog) GetStyle() string {
	return "Windows - Content Dialog with Fluent backdrop"
}

// WindowsMenu implements Menu interface for Windows Fluent Design
type WindowsMenu struct {
	items []menuItem
}

// NewWindowsMenu creates a new Windows menu
func NewWindowsMenu() *WindowsMenu {
	return &WindowsMenu{items: make([]menuItem, 0)}
}

// Render renders the Windows menu
func (w *WindowsMenu) Render() {
	fmt.Printf("[Windows] Rendering menu with %d items\n", len(w.items))
	fmt.Printf("  Style: Flyout menu, Fluent styling, %s\n", w.GetStyle())
	for idx, item := range w.items {
		fmt.Printf("    %d. %s\n", idx+1, item.label)
	}
}

// AddItem adds an item to the menu
func (w *WindowsMenu) AddItem(label string, action func()) {
	w.items = append(w.items, menuItem{label: label, action: action})
	fmt.Printf("[Windows] Added menu item: %s\n", label)
}

// GetStyle returns the menu style description
func (w *WindowsMenu) GetStyle() string {
	return "Windows - Flyout menu with Fluent design"
}

// WindowsUIFactory creates a family of Windows Fluent Design UI components
type WindowsUIFactory struct{}

// NewWindowsUIFactory creates a new Windows factory
func NewWindowsUIFactory() *WindowsUIFactory {
	return &WindowsUIFactory{}
}

// CreateButton creates a Windows button
func (w *WindowsUIFactory) CreateButton() Button {
	return NewWindowsButton("")
}

// CreateDialog creates a Windows dialog
func (w *WindowsUIFactory) CreateDialog() Dialog {
	return NewWindowsDialog()
}

// CreateMenu creates a Windows menu
func (w *WindowsUIFactory) CreateMenu() Menu {
	return NewWindowsMenu()
}

// GetThemeName returns the theme name
func (w *WindowsUIFactory) GetThemeName() string {
	return "Windows Fluent Design"
}

