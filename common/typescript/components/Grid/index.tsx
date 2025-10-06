/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import { Align, BreakpointProps, Direction, GridTheme, Justify, Width, Wrap } from './interfaces';
import { getProp, mergeTheme, responsive } from './utils';

export { responsive, media } from './utils';

export const Row = ({
  align,
  justify,
  direction,
  wrap,
  children,
  ...props
}: React.PropsWithChildren<{
  css?: CSSInterpolation;
  style?: React.CSSProperties;
  align?: Align;
  justify?: Justify;
  direction?: Direction;
  wrap?: Wrap;
}> &
  React.ComponentPropsWithoutRef<'div'> &
  BreakpointProps<Align, 'align'> &
  BreakpointProps<Justify, 'justify'> &
  BreakpointProps<Direction, 'direction'>) => {
  const { css: sx, ...restProps } = props;
  const theme = useTheme() as GridTheme;
  const themeProps = mergeTheme(theme);

  const mq = useMemo(() => responsive(themeProps.breakpoints), [themeProps]);

  const baseStyle = useMemo(
    () => css`
      display: flex;
      flex-wrap: ${wrap || 'nowrap'};
      align-items: ${align || 'normal'};
      justify-content: ${justify || 'normal'};
      flex-direction: ${direction || 'row'};
    `,
    [align, justify, direction, wrap]
  );

  const alignStyle = useMemo(
    () =>
      mq((breakpoint) => {
        const align = getProp('direction', breakpoint, props);
        return (
          align &&
          css`
            align-items: ${align};
          `
        );
      }),
    [align, mq]
  );

  const justifyStyle = useMemo(
    () =>
      mq((breakpoint) => {
        const justify = getProp('justify', breakpoint, props);
        return (
          justify &&
          css`
            justify-content: ${justify};
          `
        );
      }),
    [justify, mq]
  );

  const directionStyle = useMemo(
    () =>
      mq((breakpoint) => {
        const direction = getProp('direction', breakpoint, props);
        return (
          direction &&
          css`
            flex-direction: ${direction};
          `
        );
      }),
    [direction, mq]
  );

  const marginStyle = useMemo(
    () =>
      mq(
        (breakpoint) => css`
          margin-left: -${themeProps.gutter[breakpoint] / 2}rem;
          margin-right: -${themeProps.gutter[breakpoint] / 2}rem;
        `
      ),
    [themeProps.gutter, mq]
  );

  const style = useMemo(
    () => css([baseStyle, alignStyle, justifyStyle, directionStyle, marginStyle, sx]),
    [align, justify, direction, wrap, themeProps.gutter, sx]
  );

  return (
    <div css={style} {...restProps}>
      {children}
    </div>
  );
};

export const Col = ({
  xs,
  sm,
  md,
  lg,
  xl,
  xxl,
  children,
  ...props
}: React.PropsWithChildren<{
  css?: CSSInterpolation;
  style?: React.CSSProperties;
}> &
  React.ComponentPropsWithoutRef<'div'> &
  BreakpointProps<Width> &
  BreakpointProps<Width, 'offset'>) => {
  const { css: sx, ...restProps } = props;
  const theme = useTheme() as GridTheme;
  const themeProps = mergeTheme(theme);
  const breakpoints = {
    xs,
    sm,
    md,
    lg,
    xl,
    xxl,
  };

  const mq = useMemo(() => responsive(themeProps.breakpoints), [themeProps]);

  const baseStyle = useMemo(
    () => css`
      position: relative;
      flex: 1 0 ${typeof xs === 'number' ? (xs / 12) * 100 : 0}%;
      width: ${typeof xs === 'number' ? (xs / 12) * 100 : 100}%;
      max-width: 100%;
      box-sizing: border-box;
    `,
    [xs]
  );

  const paddingStyle = useMemo(
    () =>
      mq(
        (breakpoint) => css`
          padding-left: ${themeProps.gutter[breakpoint] / 2}rem;
          padding-right: ${themeProps.gutter[breakpoint] / 2}rem;
        `
      ),
    [mq, breakpoints]
  );

  const widthStyle = useMemo(
    () =>
      mq((breakpoint) => {
        const value = breakpoints[breakpoint];
        if (value === 'auto') {
          return css`
            flex: 1 0 0%;
            max-width: 100%;
          `;
        }

        return (
          typeof value === 'number' &&
          css`
            flex: 0 0 ${(value / 12) * 100}%;
            max-width: ${(value / 12) * 100}%;
          `
        );
      }),
    [mq, breakpoints]
  );

  const offsetStyle = useMemo(
    () =>
      mq((breakpoint) => {
        const offset = getProp('offset', breakpoint, props) as number;
        return css`
          margin-left: ${offset ? (offset / 12) * 100 : 0}%;
        `;
      }),
    [mq, breakpoints]
  );

  const style = useMemo(() => css([baseStyle, paddingStyle, widthStyle, offsetStyle, css(sx)]), [mq, breakpoints, sx]);

  return (
    <div css={style} {...restProps}>
      {children}
    </div>
  );
};
