import { UIFactory } from './UIComponents';
import { MaterialUIFactory } from './MaterialComponents';
import { IOSUIFactory } from './IOSComponents';
import { WindowsUIFactory } from './WindowsComponents';

/**
 * Theme Type
 */
export enum Theme {
  MATERIAL = 'material',
  IOS = 'ios',
  WINDOWS = 'windows'
}

/**
 * Factory Provider
 * This is a simple factory that creates the appropriate Abstract Factory
 * This demonstrates how Factory and Abstract Factory can work together
 */
export class UIFactoryProvider {
  /**
   * Creates and returns the appropriate UI Factory based on the theme
   * @param theme - The design system theme to use
   * @returns An instance of the corresponding UI Factory
   */
  static getFactory(theme: Theme): UIFactory {
    switch (theme) {
      case Theme.MATERIAL:
        return new MaterialUIFactory();
      
      case Theme.IOS:
        return new IOSUIFactory();
      
      case Theme.WINDOWS:
        return new WindowsUIFactory();
      
      default:
        throw new Error(`Unsupported theme: ${theme}`);
    }
  }

  /**
   * Creates factory from string (useful for user preferences or API responses)
   */
  static getFactoryFromString(theme: string): UIFactory {
    const normalizedTheme = theme.toLowerCase().trim();
    
    switch (normalizedTheme) {
      case 'material':
      case 'material-design':
      case 'md':
        return new MaterialUIFactory();
      
      case 'ios':
      case 'apple':
      case 'iphone':
        return new IOSUIFactory();
      
      case 'windows':
      case 'fluent':
      case 'win':
        return new WindowsUIFactory();
      
      default:
        throw new Error(`Unsupported theme: ${theme}`);
    }
  }

  /**
   * Get all supported themes
   */
  static getSupportedThemes(): Theme[] {
    return Object.values(Theme);
  }
}

