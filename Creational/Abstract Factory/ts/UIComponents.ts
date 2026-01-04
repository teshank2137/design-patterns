/**
 * Abstract Product Interfaces
 * These define the contracts for families of related UI components
 */

/**
 * Abstract Button interface
 * All concrete buttons must implement this interface
 */
export interface Button {
  render(): void;
  onClick(handler: () => void): void;
  getStyle(): string;
}

/**
 * Abstract Dialog interface
 * All concrete dialogs must implement this interface
 */
export interface Dialog {
  render(): void;
  show(): void;
  close(): void;
  setTitle(title: string): void;
  getStyle(): string;
}

/**
 * Abstract Menu interface
 * All concrete menus must implement this interface
 */
export interface Menu {
  render(): void;
  addItem(label: string, action: () => void): void;
  getStyle(): string;
}

/**
 * Abstract Factory Interface
 * This factory creates a family of related UI components
 * All components created by the same factory will have consistent styling
 */
export interface UIFactory {
  createButton(): Button;
  createDialog(): Dialog;
  createMenu(): Menu;
  getThemeName(): string;
}

