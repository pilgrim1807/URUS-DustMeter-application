/** @jsx jsx */
import { css, jsx } from '@emotion/react';

export const Color = (color: string) => css`
  color: ${color};
`;

export const BackgroundColor = (color: string) => css`
  background-color: ${color};
`;

// TODO: Add more details
export const Background = (type: string) => css`
  background: ${type};
`;
