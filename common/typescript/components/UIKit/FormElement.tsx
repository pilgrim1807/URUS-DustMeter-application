/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import { buildInputCss } from './Input';
import { Theme } from './interfaces';

type FormElementComponentProps = {
  css?: CSSInterpolation;
  success?: boolean;
  error?: unknown;
  floating?: boolean;
  block?: boolean;
} & React.ComponentPropsWithoutRef<'div'>;

export const FormElement = ({ children, success, error, floating, block, ...props }: FormElementComponentProps) => {
  const { css: sx, ...restProps } = props;
  const theme = useTheme() as Theme;

  const variables = useMemo(
    () => ({
      '--form-element-margin-bottom': theme.formElement.marginBottom,
      ...buildInputCss(theme, { success, error: !!error, floating, block }, true),
    }),
    [theme, success, error, floating, block]
  );

  return (
    <div css={[formElementStyle, theme.formElement.custom, sx]} style={variables as {}} {...restProps}>
      {children}
    </div>
  );
};

const formElementStyle = css`
  position: relative;
  margin-bottom: var(--form-element-margin-bottom);
`;
