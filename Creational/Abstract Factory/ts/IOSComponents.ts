import { Button, Dialog, Menu, UIFactory } from './UIComponents';

/**
 * iOS Button Implementation
 */
export class IOSButton implements Button {
  private clickHandler?: () => void;
  private label: string;

  constructor(label: string = 'Button') {
    this.label = label;
  }

  render(): void {
    console.log(`[iOS] Rendering button: ${this.label}`);
    console.log(`  Style: Rounded corners, System blue, ${this.getStyle()}`);
  }

  onClick(handler: () => void): void {
    this.clickHandler = handler;
    console.log(`[iOS] Button touch handler attached`);
  }

  getStyle(): string {
    return 'iOS - System button with Haptic feedback';
  }
}

/**
 * iOS Dialog (Alert) Implementation
 */
export class IOSDialog implements Dialog {
  private title: string = 'Alert';
  private isOpen: boolean = false;

  render(): void {
    console.log(`[iOS] Rendering alert: ${this.title}`);
    console.log(`  Style: Modal sheet, Blur background, ${this.getStyle()}`);
  }

  show(): void {
    this.isOpen = true;
    console.log(`[iOS] Alert "${this.title}" is now visible`);
  }

  close(): void {
    this.isOpen = false;
    console.log(`[iOS] Alert "${this.title}" dismissed`);
  }

  setTitle(title: string): void {
    this.title = title;
  }

  getStyle(): string {
    return 'iOS - Native alert with Blur effect';
  }
}

/**
 * iOS Menu Implementation
 */
export class IOSMenu implements Menu {
  private items: Array<{ label: string; action: () => void }> = [];

  render(): void {
    console.log(`[iOS] Rendering menu with ${this.items.length} items`);
    console.log(`  Style: Action sheet, Native styling, ${this.getStyle()}`);
    this.items.forEach((item, index) => {
      console.log(`    ${index + 1}. ${item.label}`);
    });
  }

  addItem(label: string, action: () => void): void {
    this.items.push({ label, action });
    console.log(`[iOS] Added menu item: ${label}`);
  }

  getStyle(): string {
    return 'iOS - Action sheet with Native controls';
  }
}

/**
 * iOS Factory
 * Creates a family of iOS UI components
 */
export class IOSUIFactory implements UIFactory {
  createButton(): Button {
    return new IOSButton();
  }

  createDialog(): Dialog {
    return new IOSDialog();
  }

  createMenu(): Menu {
    return new IOSMenu();
  }

  getThemeName(): string {
    return 'iOS';
  }
}

