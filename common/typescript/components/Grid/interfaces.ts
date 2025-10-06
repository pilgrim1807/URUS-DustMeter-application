export type GridTheme = {
  breakpoints?: {
    xs?: number;
    sm?: number;
    md?: number;
    lg?: number;
    xl?: number;
    xxl?: number;
  };
  gutter?: {
    xs?: number;
    sm?: number;
    md?: number;
    lg?: number;
    xl?: number;
    xxl?: number;
  };
};

type Required<T> = {
  [K in keyof T]-?: Required<T[K]>;
};
export type GridThemeRequired = Required<GridTheme>;

export type ThemeBreakpoints = GridThemeRequired['breakpoints'];

export type Breakpoints = {
  [K in keyof ThemeBreakpoints]: Width;
};

export type BreakpointPropKey<K extends string, Prefix extends string = ''> = Prefix extends '' ? K : `${Prefix}-${K}`;
export type BreakpointProps<T, Prefix extends string = ''> = Prefix extends '' ? {
  [K in keyof Breakpoints]?: T;
} : {
  [K in keyof Breakpoints as `${Prefix}-${K}`]?: T;
};

export type Wrap = 'wrap' | 'wrap-reverse' | 'nowrap';
export type Align = 'start' | 'center' | 'end';
export type Justify = 'start' | 'center' | 'end' | 'space-between' | 'space-around';
export type Direction = 'row' | 'row-reverse' | 'column' | 'column-reverse';
export type Width = 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 'auto';
