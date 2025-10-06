/** @jsx jsx */
import { jsx } from '@emotion/react';
import React, { CSSProperties } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import type { PolymorphicComponentPropsWithRef, PolymorphicRef } from '@common/typescript/typings';

type Props = {
  css?: CSSInterpolation;
  style?: CSSProperties;
  children?: React.ReactNode;
};

type BoxProps<C extends React.ElementType> = PolymorphicComponentPropsWithRef<C, Props>;
type BoxComponent = <C extends React.ElementType = 'div'>(props: BoxProps<C>) => React.ReactElement | null;

export const Box: BoxComponent = React.forwardRef(
  <C extends React.ElementType = 'div'>({ as, css, style, children, ...restProps }: BoxProps<C>, ref?: PolymorphicRef<C>) => {
    const Component = as || 'div';

    return (
      <Component css={css} style={style} ref={ref} {...restProps}>
        {children}
      </Component>
    );
  }
);
