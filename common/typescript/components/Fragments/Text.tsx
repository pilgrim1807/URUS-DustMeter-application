/** @jsx jsx */
import { css, jsx } from '@emotion/react';
import React from 'react';
import { PolymorphicComponentPropsWithRef, PolymorphicRef } from '@common/typescript/typings';
import { Box } from './Box';
import { CSSInterpolation } from '@emotion/serialize';

type TextAlignUnion = 'left' | 'right' | 'center';

type TextAlignComponentProps = {
  to: TextAlignUnion;
  css: CSSInterpolation
  children?: React.ReactNode;
} & React.ComponentPropsWithoutRef<'span'>;

export const TextAlignTo = (to: TextAlignUnion) => css`
  text-align: ${to} !important;
`;

export const TextAlign = React.forwardRef(
  <C extends React.ElementType = 'span'>(
    { as, children, to, css: sx, ...restProps }: PolymorphicComponentPropsWithRef<C, TextAlignComponentProps>,
    ref?: PolymorphicRef<C>
  ) => {
    return (
      <Box as={as || 'span'} ref={ref} css={[TextAlignTo(to), sx]} {...restProps}>
        {children}
      </Box>
    );
  }
);
