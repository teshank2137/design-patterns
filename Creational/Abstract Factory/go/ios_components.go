package main

import "fmt"

// IOSButton implements Button interface for iOS
type IOSButton struct {
	clickHandler func()
	label        string
}

// NewIOSButton creates a new iOS button
func NewIOSButton(label string) *IOSButton {
	if label == "" {
		label = "Button"
	}
	return &IOSButton{label: label}
}

// Render renders the iOS button
func (i *IOSButton) Render() {
	fmt.Printf("[iOS] Rendering button: %s\n", i.label)
	fmt.Printf("  Style: Rounded corners, System blue, %s\n", i.GetStyle())
}

// OnClick attaches a touch handler
func (i *IOSButton) OnClick(handler func()) {
	i.clickHandler = handler
	fmt.Println("[iOS] Button touch handler attached")
}

// GetStyle returns the button style description
func (i *IOSButton) GetStyle() string {
	return "iOS - System button with Haptic feedback"
}

// IOSDialog implements Dialog interface for iOS
type IOSDialog struct {
	title  string
	isOpen bool
}

// NewIOSDialog creates a new iOS dialog (alert)
func NewIOSDialog() *IOSDialog {
	return &IOSDialog{title: "Alert"}
}

// Render renders the iOS alert
func (i *IOSDialog) Render() {
	fmt.Printf("[iOS] Rendering alert: %s\n", i.title)
	fmt.Printf("  Style: Modal sheet, Blur background, %s\n", i.GetStyle())
}

// Show displays the alert
func (i *IOSDialog) Show() {
	i.isOpen = true
	fmt.Printf("[iOS] Alert \"%s\" is now visible\n", i.title)
}

// Close dismisses the alert
func (i *IOSDialog) Close() {
	i.isOpen = false
	fmt.Printf("[iOS] Alert \"%s\" dismissed\n", i.title)
}

// SetTitle sets the alert title
func (i *IOSDialog) SetTitle(title string) {
	i.title = title
}

// GetStyle returns the dialog style description
func (i *IOSDialog) GetStyle() string {
	return "iOS - Native alert with Blur effect"
}

// IOSMenu implements Menu interface for iOS
type IOSMenu struct {
	items []menuItem
}

// NewIOSMenu creates a new iOS menu
func NewIOSMenu() *IOSMenu {
	return &IOSMenu{items: make([]menuItem, 0)}
}

// Render renders the iOS menu
func (i *IOSMenu) Render() {
	fmt.Printf("[iOS] Rendering menu with %d items\n", len(i.items))
	fmt.Printf("  Style: Action sheet, Native styling, %s\n", i.GetStyle())
	for idx, item := range i.items {
		fmt.Printf("    %d. %s\n", idx+1, item.label)
	}
}

// AddItem adds an item to the menu
func (i *IOSMenu) AddItem(label string, action func()) {
	i.items = append(i.items, menuItem{label: label, action: action})
	fmt.Printf("[iOS] Added menu item: %s\n", label)
}

// GetStyle returns the menu style description
func (i *IOSMenu) GetStyle() string {
	return "iOS - Action sheet with Native controls"
}

// IOSUIFactory creates a family of iOS UI components
type IOSUIFactory struct{}

// NewIOSUIFactory creates a new iOS factory
func NewIOSUIFactory() *IOSUIFactory {
	return &IOSUIFactory{}
}

// CreateButton creates an iOS button
func (i *IOSUIFactory) CreateButton() Button {
	return NewIOSButton("")
}

// CreateDialog creates an iOS dialog
func (i *IOSUIFactory) CreateDialog() Dialog {
	return NewIOSDialog()
}

// CreateMenu creates an iOS menu
func (i *IOSUIFactory) CreateMenu() Menu {
	return NewIOSMenu()
}

// GetThemeName returns the theme name
func (i *IOSUIFactory) GetThemeName() string {
	return "iOS"
}
