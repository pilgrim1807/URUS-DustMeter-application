/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo } from 'react';
import { Theme } from './interfaces';
import { CSSInterpolation } from '@emotion/serialize';

type LabelComponentProps = {css?: CSSInterpolation;} & React.ComponentPropsWithoutRef<'label'>;

export const Label = ({ children, css: sx, ...restProps }: LabelComponentProps) => {
  const theme = useTheme() as Theme;

  const variables = useMemo(
    () => ({
      '--label-font-size': theme.label.fontSize,
      '--label-font-weight': theme.label.fontWeight,
      '--label-line-height': theme.label.lineHeight,
      '--label-margin-bottom': theme.label.marginBottom,
      '--label-color': theme.label.color || theme.colors.dark,
    }),
    [theme]
  );

  const labelCss = useMemo(() => css([labelStyle, theme.label.custom]), [theme]);

  return (
    <label css={[labelCss, sx]} style={variables as {}} {...restProps}>
      {children}
    </label>
  );
};

const labelStyle = css`
  display: block;
  font-size: var(--label-font-size);
  font-weight: var(--label-font-weight);
  line-height: var(--label-line-height);
  margin-bottom: var(--label-margin-bottom);
  color: var(--label-color);
`;
