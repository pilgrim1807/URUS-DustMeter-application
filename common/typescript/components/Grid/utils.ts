import { css } from '@emotion/react';
import { BreakpointPropKey, BreakpointProps, GridTheme, GridThemeRequired, ThemeBreakpoints } from './interfaces';

export const DefaultTheme: GridThemeRequired = {
  breakpoints: {
    xs: 480,
    sm: 768,
    md: 1024,
    lg: 1280,
    xl: 1440,
    xxl: 1920,
  },
  gutter: {
    xs: 1.875,
    sm: 1.875,
    md: 1.875,
    lg: 1.875,
    xl: 1.875,
    xxl: 1.875,
  },
};

export const mergeTheme = (propTheme: Partial<GridTheme>) =>
  ({
    ...DefaultTheme,
    ...propTheme,
  } as GridThemeRequired);

export const media = (breakpoints: ThemeBreakpoints, breakpoint: keyof ThemeBreakpoints): string => {
  return `@media (min-width: ${breakpoints[breakpoint]}px)`;
};

export const responsive = (breakpoints: ThemeBreakpoints) => {
  return (mapper: (value: keyof ThemeBreakpoints) => any) => {
    return Object.keys(breakpoints).map((breakpoint) => {
      return css`
        ${media(breakpoints, breakpoint as keyof ThemeBreakpoints)} {
          ${mapper(breakpoint as keyof ThemeBreakpoints)}
        }
      `;
    });
  };
};

export const getProp = <K extends string, B extends keyof ThemeBreakpoints, P extends BreakpointProps<any, K>>(
  key: K,
  breakpoint: B,
  props: P
) => {
  return props[`${key}-${breakpoint}` as keyof P] as P[BreakpointPropKey<B, K>];
};
