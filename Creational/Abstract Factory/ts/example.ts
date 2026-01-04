import { UIFactoryProvider, Theme } from './UIFactoryProvider';
import { UIFactory } from './UIComponents';

/**
 * Example demonstrating the Abstract Factory Pattern
 * 
 * KEY DIFFERENCE FROM FACTORY PATTERN:
 * - Factory Pattern: Creates ONE type of object (e.g., PaymentProcessor)
 * - Abstract Factory Pattern: Creates a FAMILY of related objects (Button + Dialog + Menu)
 * 
 * The Abstract Factory ensures all components from the same factory
 * have consistent styling and work together harmoniously.
 */

/**
 * Application class that uses the Abstract Factory
 * This demonstrates how client code uses the factory to create
 * a complete UI with consistent theming
 */
class Application {
  private factory: UIFactory;
  private button: any;
  private dialog: any;
  private menu: any;

  constructor(factory: UIFactory) {
    this.factory = factory;
    this.initializeUI();
  }

  private initializeUI(): void {
    console.log(`\n=== Initializing ${this.factory.getThemeName()} Application ===`);
    
    // Create a family of related components
    // All components will have consistent styling
    this.button = this.factory.createButton();
    this.dialog = this.factory.createDialog();
    this.menu = this.factory.createMenu();
  }

  public render(): void {
    console.log('\n--- Rendering UI Components ---');
    this.button.render();
    this.dialog.render();
    this.menu.render();
  }

  public setupInteractions(): void {
    console.log('\n--- Setting up Interactions ---');
    this.button.onClick(() => {
      console.log('Button clicked!');
      this.dialog.show();
    });

    this.menu.addItem('Save', () => console.log('Saving...'));
    this.menu.addItem('Open', () => console.log('Opening...'));
    this.menu.addItem('Exit', () => console.log('Exiting...'));
  }
}

/**
 * Main example function
 */
async function abstractFactoryExample() {
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║     ABSTRACT FACTORY PATTERN - UI Component Example      ║');
  console.log('╚════════════════════════════════════════════════════════════╝');

  // Example 1: Material Design Application
  console.log('\n\n📱 EXAMPLE 1: Material Design Application');
  console.log('═══════════════════════════════════════════════════════════');
  const materialFactory = UIFactoryProvider.getFactory(Theme.MATERIAL);
  const materialApp = new Application(materialFactory);
  materialApp.setupInteractions();
  materialApp.render();

  // Example 2: iOS Application
  console.log('\n\n📱 EXAMPLE 2: iOS Application');
  console.log('═══════════════════════════════════════════════════════════');
  const iosFactory = UIFactoryProvider.getFactory(Theme.IOS);
  const iosApp = new Application(iosFactory);
  iosApp.setupInteractions();
  iosApp.render();

  // Example 3: Windows Application
  console.log('\n\n📱 EXAMPLE 3: Windows Fluent Design Application');
  console.log('═══════════════════════════════════════════════════════════');
  const windowsFactory = UIFactoryProvider.getFactory(Theme.WINDOWS);
  const windowsApp = new Application(windowsFactory);
  windowsApp.setupInteractions();
  windowsApp.render();

  // Example 4: Dynamic theme selection
  console.log('\n\n📱 EXAMPLE 4: Dynamic Theme Selection');
  console.log('═══════════════════════════════════════════════════════════');
  const themes = ['material', 'ios', 'windows'];
  
  for (const theme of themes) {
    try {
      const factory = UIFactoryProvider.getFactoryFromString(theme);
      console.log(`\nCreating ${factory.getThemeName()} components:`);
      
      const button = factory.createButton();
      const dialog = factory.createDialog();
      const menu = factory.createMenu();
      
      button.render();
      dialog.setTitle('Dynamic Dialog');
      dialog.render();
      menu.addItem('Item 1', () => {});
      menu.render();
    } catch (error) {
      console.error(`Error with theme ${theme}:`, error);
    }
  }

  // Example 5: Demonstrating consistency
  console.log('\n\n📱 EXAMPLE 5: Component Consistency');
  console.log('═══════════════════════════════════════════════════════════');
  console.log('All components from the same factory share the same design language:');
  
  const factory = UIFactoryProvider.getFactory(Theme.MATERIAL);
  const components = {
    button: factory.createButton(),
    dialog: factory.createDialog(),
    menu: factory.createMenu()
  };

  console.log(`\nButton style: ${components.button.getStyle()}`);
  console.log(`Dialog style: ${components.dialog.getStyle()}`);
  console.log(`Menu style: ${components.menu.getStyle()}`);
  console.log('\n✅ All components are consistent with Material Design!');
}

/**
 * Helper function to create a themed application
 * This shows how the Abstract Factory pattern is used in practice
 */
export function createThemedApplication(theme: string): Application {
  const factory = UIFactoryProvider.getFactoryFromString(theme);
  return new Application(factory);
}

// Run the example if this file is executed directly
// Note: This check works in Node.js environments
declare const require: any;
declare const module: any;
if (typeof require !== 'undefined' && require.main === module) {
  abstractFactoryExample().catch(console.error);
}

