type RGBA = {
  red: number;
  green: number;
  blue: number;
  alpha: number;
};

type HEX = string;

export class Color {
  private readonly red: number;
  private readonly green: number;
  private readonly blue: number;
  private readonly alpha: number;

  constructor(color: RGBA | HEX) {
    if (typeof color === 'string') {
      const { red, green, blue, alpha } = this.hexToRGBA(color);
      this.red = red;
      this.green = green;
      this.blue = blue;
      this.alpha = alpha;
    } else {
      this.validateRGBA(color);
      this.red = color.red;
      this.green = color.green;
      this.blue = color.blue;
      this.alpha = color.alpha;
    }
  }

  private validateRGBA(color: RGBA) {
    if (color.red < 0 || color.red > 255) {
      throw new Error(`Invalid red value: ${color.red}`);
    }
    if (color.green < 0 || color.green > 255) {
      throw new Error(`Invalid green value: ${color.green}`);
    }
    if (color.blue < 0 || color.blue > 255) {
      throw new Error(`Invalid blue value: ${color.blue}`);
    }
    if (color.alpha < 0 || color.alpha > 1) {
      throw new Error(`Invalid alpha value: ${color.alpha}`);
    }
  }

  private rgbaToHex(color: RGBA): HEX {
    let hex = [color.red.toString(16), color.green.toString(16), color.blue.toString(16)];
    if (color.alpha) {
      let alpha = Math.max(Math.min(color.alpha, 1), 0);
      hex.push(Math.round(alpha * 255).toString(16));
    }
    return '#' + hex.map((i) => (i.length < 2 ? '0' + i : i)).join('');
  }

  /*
   * Recognizes the following forms:
   * - three-digit  (#RGB)
   * - six-digit (#RRGGBB)
   * - four-digit  (#RGBA)
   * - eight-digit (#RRGGBBAA)
   */
  private hexToRGBA(color: HEX): RGBA {
    if (/^#(?:[0-9a-fA-F]{3}){1}$/.test(color)) {
      // #RGB
      return {
        red: parseInt(color.substring(1, 2) + color.substring(1, 2), 16),
        green: parseInt(color.substring(2, 3) + color.substring(2, 3), 16),
        blue: parseInt(color.substring(3, 4) + color.substring(3, 4), 16),
        alpha: 1,
      };
    } else if (/^#(?:[0-9a-fA-F]{3}){2}$/.test(color)) {
      // #RRGGBB
      return {
        red: parseInt(color.substring(1, 3), 16),
        green: parseInt(color.substring(3, 5), 16),
        blue: parseInt(color.substring(5, 7), 16),
        alpha: 1,
      };
    } else if (/^#(?:[0-9a-fA-F]{4}){1}$/.test(color)) {
      // #RGBA
      return {
        red: parseInt(color.substring(1, 2) + color.substring(1, 2), 16),
        green: parseInt(color.substring(2, 3) + color.substring(2, 3), 16),
        blue: parseInt(color.substring(3, 4) + color.substring(3, 4), 16),
        alpha: parseInt(color.substring(4, 5) + color.substring(4, 5), 16) / 255,
      };
    } else if (/^#(?:[0-9a-fA-F]{4}){2}$/.test(color)) {
      // #RRGGBBAA
      return {
        red: parseInt(color.substring(1, 3), 16),
        green: parseInt(color.substring(3, 5), 16),
        blue: parseInt(color.substring(5, 7), 16),
        alpha: parseInt(color.substring(7, 9), 16) / 255,
      };
    }
    throw new Error('invalid hex color');
  }

  public getRGBA(): RGBA {
    return {
      red: this.red,
      green: this.green,
      blue: this.blue,
      alpha: this.alpha,
    };
  }

  public getHEX(): HEX {
    return this.rgbaToHex({ red: this.red, green: this.green, blue: this.blue, alpha: this.alpha });
  }
}
