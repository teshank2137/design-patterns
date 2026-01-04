import { Button, Dialog, Menu, UIFactory } from './UIComponents';

/**
 * Material Design Button Implementation
 */
export class MaterialButton implements Button {
  private clickHandler?: () => void;
  private label: string;

  constructor(label: string = 'Button') {
    this.label = label;
  }

  render(): void {
    console.log(`[Material] Rendering button: ${this.label}`);
    console.log(`  Style: Elevated, Ripple effect, ${this.getStyle()}`);
  }

  onClick(handler: () => void): void {
    this.clickHandler = handler;
    console.log(`[Material] Button click handler attached`);
  }

  getStyle(): string {
    return 'Material Design - Flat/Elevated with Ripple';
  }
}

/**
 * Material Design Dialog Implementation
 */
export class MaterialDialog implements Dialog {
  private title: string = 'Dialog';
  private isOpen: boolean = false;

  render(): void {
    console.log(`[Material] Rendering dialog: ${this.title}`);
    console.log(`  Style: Modal overlay, Backdrop blur, ${this.getStyle()}`);
  }

  show(): void {
    this.isOpen = true;
    console.log(`[Material] Dialog "${this.title}" is now visible`);
  }

  close(): void {
    this.isOpen = false;
    console.log(`[Material] Dialog "${this.title}" closed`);
  }

  setTitle(title: string): void {
    this.title = title;
  }

  getStyle(): string {
    return 'Material Design - Card-based with Elevation';
  }
}

/**
 * Material Design Menu Implementation
 */
export class MaterialMenu implements Menu {
  private items: Array<{ label: string; action: () => void }> = [];

  render(): void {
    console.log(`[Material] Rendering menu with ${this.items.length} items`);
    console.log(`  Style: Dropdown, Paper elevation, ${this.getStyle()}`);
    this.items.forEach((item, index) => {
      console.log(`    ${index + 1}. ${item.label}`);
    });
  }

  addItem(label: string, action: () => void): void {
    this.items.push({ label, action });
    console.log(`[Material] Added menu item: ${label}`);
  }

  getStyle(): string {
    return 'Material Design - Paper menu with Dividers';
  }
}

/**
 * Material Design Factory
 * Creates a family of Material Design UI components
 */
export class MaterialUIFactory implements UIFactory {
  createButton(): Button {
    return new MaterialButton();
  }

  createDialog(): Dialog {
    return new MaterialDialog();
  }

  createMenu(): Menu {
    return new MaterialMenu();
  }

  getThemeName(): string {
    return 'Material Design';
  }
}

