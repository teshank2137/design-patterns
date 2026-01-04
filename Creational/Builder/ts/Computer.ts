/**
 * Product: Computer
 * The complex object that will be built by the Builder
 */
export class Computer {
  private cpu: string = '';
  private ram: string = '';
  private storage: string = '';
  private gpu: string = '';
  private motherboard: string = '';
  private powerSupply: string = '';
  private cooling: string = '';
  private case: string = '';
  private operatingSystem: string = '';

  // Getters for all components
  getCPU(): string {
    return this.cpu;
  }

  getRAM(): string {
    return this.ram;
  }

  getStorage(): string {
    return this.storage;
  }

  getGPU(): string {
    return this.gpu;
  }

  getMotherboard(): string {
    return this.motherboard;
  }

  getPowerSupply(): string {
    return this.powerSupply;
  }

  getCooling(): string {
    return this.cooling;
  }

  getCase(): string {
    return this.case;
  }

  getOperatingSystem(): string {
    return this.operatingSystem;
  }

  // Setters (used by Builder)
  setCPU(cpu: string): void {
    this.cpu = cpu;
  }

  setRAM(ram: string): void {
    this.ram = ram;
  }

  setStorage(storage: string): void {
    this.storage = storage;
  }

  setGPU(gpu: string): void {
    this.gpu = gpu;
  }

  setMotherboard(motherboard: string): void {
    this.motherboard = motherboard;
  }

  setPowerSupply(powerSupply: string): void {
    this.powerSupply = powerSupply;
  }

  setCooling(cooling: string): void {
    this.cooling = cooling;
  }

  setCase(caseType: string): void {
    this.case = caseType;
  }

  setOperatingSystem(os: string): void {
    this.operatingSystem = os;
  }

  /**
   * Get a summary of the computer configuration
   */
  getSpecification(): string {
    const specs = [
      `CPU: ${this.cpu || 'Not specified'}`,
      `RAM: ${this.ram || 'Not specified'}`,
      `Storage: ${this.storage || 'Not specified'}`,
      `GPU: ${this.gpu || 'Not specified'}`,
      `Motherboard: ${this.motherboard || 'Not specified'}`,
      `Power Supply: ${this.powerSupply || 'Not specified'}`,
      `Cooling: ${this.cooling || 'Not specified'}`,
      `Case: ${this.case || 'Not specified'}`,
      `Operating System: ${this.operatingSystem || 'Not specified'}`
    ];
    return specs.join('\n');
  }

  /**
   * Calculate estimated price (simplified)
   */
  getEstimatedPrice(): number {
    let price = 0;
    // Simplified pricing logic
    if (this.cpu.includes('i9') || this.cpu.includes('Ryzen 9')) price += 500;
    else if (this.cpu.includes('i7') || this.cpu.includes('Ryzen 7')) price += 350;
    else if (this.cpu.includes('i5') || this.cpu.includes('Ryzen 5')) price += 200;
    else if (this.cpu) price += 100;

    if (this.ram.includes('32GB')) price += 200;
    else if (this.ram.includes('16GB')) price += 100;
    else if (this.ram.includes('8GB')) price += 50;

    if (this.storage.includes('2TB')) price += 200;
    else if (this.storage.includes('1TB')) price += 100;
    else if (this.storage.includes('512GB')) price += 60;

    if (this.gpu.includes('RTX 4090') || this.gpu.includes('RX 7900')) price += 1500;
    else if (this.gpu.includes('RTX 4080') || this.gpu.includes('RX 7800')) price += 1000;
    else if (this.gpu.includes('RTX 4070') || this.gpu.includes('RX 7700')) price += 600;
    else if (this.gpu) price += 200;

    if (this.motherboard) price += 150;
    if (this.powerSupply) price += 100;
    if (this.cooling) price += 80;
    if (this.case) price += 100;
    if (this.operatingSystem) price += 100;

    return price;
  }
}

