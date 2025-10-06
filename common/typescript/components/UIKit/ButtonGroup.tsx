/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import { Theme } from './interfaces';

type ButtonGroupProps = {
  css?: CSSInterpolation;
} & React.ComponentPropsWithoutRef<'div'>;

export const ButtonGroup = ({ css: sx, children, ...restProps }: ButtonGroupProps) => {
  const theme = useTheme() as Theme;

  return (
    <div css={[buttonGroupCss, sx]} {...restProps}>
      {children}
    </div>
  );
};

const buttonGroupCss = css`
  display: flex;

  > * {
    margin-right: 0.5rem;

    &:last-child {
      margin-right: 0;
    }
  }
`;
