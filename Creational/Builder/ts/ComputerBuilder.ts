import { Computer } from './Computer';

/**
 * Builder Interface
 * Defines the steps to build a Computer
 */
export interface ComputerBuilder {
  buildCPU(cpu: string): ComputerBuilder;
  buildRAM(ram: string): ComputerBuilder;
  buildStorage(storage: string): ComputerBuilder;
  buildGPU(gpu: string): ComputerBuilder;
  buildMotherboard(motherboard: string): ComputerBuilder;
  buildPowerSupply(powerSupply: string): ComputerBuilder;
  buildCooling(cooling: string): ComputerBuilder;
  buildCase(caseType: string): ComputerBuilder;
  installOperatingSystem(os: string): ComputerBuilder;
  build(): Computer;
  reset(): ComputerBuilder;
}

/**
 * Concrete Builder: StandardComputerBuilder
 * Implements the building steps for a standard computer
 */
export class StandardComputerBuilder implements ComputerBuilder {
  private computer: Computer;

  constructor() {
    this.reset();
  }

  reset(): ComputerBuilder {
    this.computer = new Computer();
    return this;
  }

  buildCPU(cpu: string): ComputerBuilder {
    console.log(`[Builder] Installing CPU: ${cpu}`);
    this.computer.setCPU(cpu);
    return this;
  }

  buildRAM(ram: string): ComputerBuilder {
    console.log(`[Builder] Installing RAM: ${ram}`);
    this.computer.setRAM(ram);
    return this;
  }

  buildStorage(storage: string): ComputerBuilder {
    console.log(`[Builder] Installing Storage: ${storage}`);
    this.computer.setStorage(storage);
    return this;
  }

  buildGPU(gpu: string): ComputerBuilder {
    console.log(`[Builder] Installing GPU: ${gpu}`);
    this.computer.setGPU(gpu);
    return this;
  }

  buildMotherboard(motherboard: string): ComputerBuilder {
    console.log(`[Builder] Installing Motherboard: ${motherboard}`);
    this.computer.setMotherboard(motherboard);
    return this;
  }

  buildPowerSupply(powerSupply: string): ComputerBuilder {
    console.log(`[Builder] Installing Power Supply: ${powerSupply}`);
    this.computer.setPowerSupply(powerSupply);
    return this;
  }

  buildCooling(cooling: string): ComputerBuilder {
    console.log(`[Builder] Installing Cooling: ${cooling}`);
    this.computer.setCooling(cooling);
    return this;
  }

  buildCase(caseType: string): ComputerBuilder {
    console.log(`[Builder] Installing Case: ${caseType}`);
    this.computer.setCase(caseType);
    return this;
  }

  installOperatingSystem(os: string): ComputerBuilder {
    console.log(`[Builder] Installing Operating System: ${os}`);
    this.computer.setOperatingSystem(os);
    return this;
  }

  build(): Computer {
    const result = this.computer;
    this.reset(); // Reset for next build
    return result;
  }
}

