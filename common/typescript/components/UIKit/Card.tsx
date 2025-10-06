/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import { CSSInterpolation } from "@emotion/serialize";
import React, { useMemo } from 'react';
import { Theme } from './interfaces';

type CardComponentProps = {css?: CSSInterpolation} & React.ComponentPropsWithoutRef<'div'>;

export const Card = ({ children, css, ...restProps }: CardComponentProps) => {
  const theme = useTheme() as Theme;

  const variables = useMemo(
    () => ({
      '--card-border-radius': theme.card.borderRadius,
      '--card-background-color': theme.card.backgroundColor,
      '--card-padding-y': theme.card.paddingY,
      '--card-padding-x': theme.card.paddingX,
      '--card-padding-left': theme.card.paddingLeft,
      '--card-padding-right': theme.card.paddingRight,
      '--card-padding-top': theme.card.paddingTop,
      '--card-padding-bottom': theme.card.paddingBottom,
    }),
    [theme]
  );

  return (
    <div css={[cardCss, theme.card.custom, css]} style={variables as {}} {...restProps}>
      {children}
    </div>
  );
};

const cardCss = css`
  display: block;
  border-radius: var(--card-border-radius);
  background-color: var(--card-background-color);
  padding-left: var(--card-padding-left, var(--card-padding-x));
  padding-right: var(--card-padding-right, var(--card-padding-x));
  padding-top: var(--card-padding-top, var(--card-padding-y));
  padding-bottom: var(--card-padding-bottom, var(--card-padding-y));
`;
