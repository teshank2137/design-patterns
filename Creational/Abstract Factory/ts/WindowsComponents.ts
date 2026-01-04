import { Button, Dialog, Menu, UIFactory } from './UIComponents';

/**
 * Windows Fluent Design Button Implementation
 */
export class WindowsButton implements Button {
  private clickHandler?: () => void;
  private label: string;

  constructor(label: string = 'Button') {
    this.label = label;
  }

  render(): void {
    console.log(`[Windows] Rendering button: ${this.label}`);
    console.log(`  Style: Fluent design, Acrylic effect, ${this.getStyle()}`);
  }

  onClick(handler: () => void): void {
    this.clickHandler = handler;
    console.log(`[Windows] Button click handler attached`);
  }

  getStyle(): string {
    return 'Windows - Fluent Design with Acrylic';
  }
}

/**
 * Windows Fluent Design Dialog Implementation
 */
export class WindowsDialog implements Dialog {
  private title: string = 'Dialog';
  private isOpen: boolean = false;

  render(): void {
    console.log(`[Windows] Rendering dialog: ${this.title}`);
    console.log(`  Style: Content dialog, Backdrop, ${this.getStyle()}`);
  }

  show(): void {
    this.isOpen = true;
    console.log(`[Windows] Content dialog "${this.title}" is now visible`);
  }

  close(): void {
    this.isOpen = false;
    console.log(`[Windows] Content dialog "${this.title}" closed`);
  }

  setTitle(title: string): void {
    this.title = title;
  }

  getStyle(): string {
    return 'Windows - Content Dialog with Fluent backdrop';
  }
}

/**
 * Windows Fluent Design Menu Implementation
 */
export class WindowsMenu implements Menu {
  private items: Array<{ label: string; action: () => void }> = [];

  render(): void {
    console.log(`[Windows] Rendering menu with ${this.items.length} items`);
    console.log(`  Style: Flyout menu, Fluent styling, ${this.getStyle()}`);
    this.items.forEach((item, index) => {
      console.log(`    ${index + 1}. ${item.label}`);
    });
  }

  addItem(label: string, action: () => void): void {
    this.items.push({ label, action });
    console.log(`[Windows] Added menu item: ${label}`);
  }

  getStyle(): string {
    return 'Windows - Flyout menu with Fluent design';
  }
}

/**
 * Windows Factory
 * Creates a family of Windows Fluent Design UI components
 */
export class WindowsUIFactory implements UIFactory {
  createButton(): Button {
    return new WindowsButton();
  }

  createDialog(): Dialog {
    return new WindowsDialog();
  }

  createMenu(): Menu {
    return new WindowsMenu();
  }

  getThemeName(): string {
    return 'Windows Fluent Design';
  }
}

