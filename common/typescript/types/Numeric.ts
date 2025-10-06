export default class Numeric {
  static numberOrNil(value: string): number | null {
    const num = parseFloat(value);
    if (isNaN(num)) {
      return null;
    }

    return num;
  }

  static numberOrUndefined(value: string): number | undefined {
    const num = parseFloat(value);
    if (isNaN(num)) {
      return undefined;
    }

    return num;
  }
}
