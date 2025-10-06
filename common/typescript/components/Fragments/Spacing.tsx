/** @jsx jsx */
import { css, jsx } from '@emotion/react';
import React, { useMemo } from 'react';
import { PolymorphicComponentPropsWithRef, PolymorphicRef } from '@common/typescript/typings';
import { Box } from './Box';

type SpacingUnion = 0 | 1 | 2 | 3 | 4 | 5 | 6 | string;

type SpacingComponentProps = {
  x?: SpacingUnion;
  y?: SpacingUnion;
  t?: SpacingUnion;
  r?: SpacingUnion;
  b?: SpacingUnion;
  l?: SpacingUnion;
  children?: React.ReactNode;
} & React.ComponentPropsWithoutRef<'span'>;

const mapSizeToRem = (size: SpacingUnion) => {
  switch (size) {
    case 0:
      return '0rem';
    case 1:
      return '0.125rem';
    case 2:
      return '0.25rem';
    case 3:
      return '0.5rem';
    case 4:
      return '1rem';
    case 5:
      return '1.5rem';
    case 6:
      return '2.5rem';
    default:
      return size;
  }
};

/** Spacing */

export const SpacingT = (size: SpacingUnion) => css`
  padding-top: ${mapSizeToRem(size)};
`;

export const SpacingB = (size: SpacingUnion) => css`
  padding-bottom: ${mapSizeToRem(size)};
`;

export const SpacingL = (size: SpacingUnion) => css`
  padding-left: ${mapSizeToRem(size)};
`;

export const SpacingR = (size: SpacingUnion) => css`
  padding-right: ${mapSizeToRem(size)};
`;

export const SpacingX = (size: SpacingUnion) => css`
  ${SpacingL(size)}
  ${SpacingR(size)}
`;

export const SpacingY = (size: SpacingUnion) => css`
  ${SpacingT(size)}
  ${SpacingB(size)}
`;

export const Spacing = React.forwardRef(
  <C extends React.ElementType = 'div'>(
    { as, children, x, y, t, r, b, l, ...restProps }: PolymorphicComponentPropsWithRef<C, SpacingComponentProps>,
    ref?: PolymorphicRef<C>
  ) => {
    const spacingX = useMemo(() => (x ? SpacingX(x) : ''), [x]);
    const spacingY = useMemo(() => (y ? SpacingY(y) : ''), [y]);
    const spacingT = useMemo(() => (t ? SpacingT(t) : ''), [t]);
    const spacingR = useMemo(() => (r ? SpacingR(r) : ''), [r]);
    const spacingB = useMemo(() => (b ? SpacingB(b) : ''), [b]);
    const spacingL = useMemo(() => (l ? SpacingL(l) : ''), [l]);

    return (
      <Box as={as || 'div'} ref={ref} css={[spacingX, spacingY, spacingT, spacingR, spacingB, spacingL]} {...restProps}>
        {children}
      </Box>
    );
  }
);

/** Margin */

export const MarginT = (size: SpacingUnion) => css`
  margin-top: ${mapSizeToRem(size)};
`;

export const MarginB = (size: SpacingUnion) => css`
  margin-bottom: ${mapSizeToRem(size)};
`;

export const MarginL = (size: SpacingUnion) => css`
  margin-left: ${mapSizeToRem(size)};
`;

export const MarginR = (size: SpacingUnion) => css`
  margin-right: ${mapSizeToRem(size)};
`;

export const MarginX = (size: SpacingUnion) => css`
  ${MarginL(size)}
  ${MarginR(size)}
`;

export const MarginY = (size: SpacingUnion) => css`
  ${MarginT(size)}
  ${MarginB(size)}
`;

export const Margin = React.forwardRef(
  <C extends React.ElementType = 'div'>(
    { as, children, x, y, t, r, b, l, ...restProps }: PolymorphicComponentPropsWithRef<C, SpacingComponentProps>,
    ref?: PolymorphicRef<C>
  ) => {
    const marginX = useMemo(() => (x ? MarginX(x) : ''), [x]);
    const marginY = useMemo(() => (y ? MarginY(y) : ''), [y]);
    const marginT = useMemo(() => (t ? MarginT(t) : ''), [t]);
    const marginR = useMemo(() => (r ? MarginR(r) : ''), [r]);
    const marginB = useMemo(() => (b ? MarginB(b) : ''), [b]);
    const marginL = useMemo(() => (l ? MarginL(l) : ''), [l]);

    return (
      <Box as={as || 'div'} ref={ref} css={[marginX, marginY, marginT, marginR, marginB, marginL]} {...restProps}>
        {children}
      </Box>
    );
  }
);
