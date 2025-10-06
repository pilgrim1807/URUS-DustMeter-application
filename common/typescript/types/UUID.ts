import { isUUID } from 'class-validator';

const notNullUUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

export default class UUID {
  constructor(private readonly value: string) {
    this.validate();
  }

  public valueOf(): string {
    return this.value;
  }

  public toString(): string {
    return this.value;
  }

  public isNil(): boolean {
    return !notNullUUID.test(this.value);
  }

  private validate(): void {
    if (!isUUID(this.value)) {
      throw new Error(`wrong uuid format: ${this.value}`);
    }
  }
}
