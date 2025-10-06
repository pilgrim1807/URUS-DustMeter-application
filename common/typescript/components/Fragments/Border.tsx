/** @jsx jsx */
import { css, jsx } from '@emotion/react';

type BorderRadiusUnion = 0 | 1 | 2 | 3 | 4 | 5 | 6 | string;
type BorderWidthUnion = 0 | 1| 2 | 3 | 4 | 5 | 6 | string;
type BorderStyleUnion = 'none' | 'solid' | 'dashed' | 'dotted' | 'double';

const mapBorderRadiusToRem = (size: BorderRadiusUnion) => {
  switch (size) {
    case 0:
      return '0rem';
    case 1:
      return '0.25rem';
    case 2:
      return '0.5rem';
    case 3:
      return '1rem';
    case 4:
      return '1.5rem';
    case 5:
      return '2.5rem';
    case 6:
      return '3rem';
    default:
      return size;
  }
};

const mapBorderWidthToRem = (size: BorderRadiusUnion) => {
  switch (size) {
    case 0:
      return '0rem';
    case 1:
      return '0.0625rem';
    case 2:
      return '0.125rem';
    case 3:
      return '0.25rem';
    case 4:
      return '0.5rem';
    case 5:
      return '0.4375rem';
    case 6:
      return '0.5rem';
    default:
      return size;
  }
};

export const BorderRadius = (size: BorderRadiusUnion) => css`
  border-radius: ${mapBorderRadiusToRem(size)};
`;
export const RadiusCircle = () => BorderRadius('100%');

export const BorderBottomStyle = (style: BorderStyleUnion) => css`
  border-bottom-style: ${style};
`;
export const BorderTopStyle = (style: BorderStyleUnion) => css`
  border-top-style: ${style};
`;
export const BorderLeftStyle = (style: BorderStyleUnion) => css`
  border-left-style: ${style};
`;
export const BorderRightStyle = (style: BorderStyleUnion) => css`
  border-right-style: ${style};
`;

export const BorderStyle = (style: BorderStyleUnion) => css`
  border-style: ${style};
`;
export const BorderSolid = () => BorderStyle('solid');
export const BorderDashed = () => BorderStyle('dashed');
export const BorderDotted = () => BorderStyle('dotted');
export const BorderDouble = () => BorderStyle('double');
export const NoBorder = () => BorderStyle('none');

export const BorderWidth = (width: BorderWidthUnion) => css`
  border-width: ${mapBorderWidthToRem(width)};
`;
export const BorderTopWidth = (width: BorderWidthUnion) => css`
  border-top-width: ${mapBorderWidthToRem(width)};
`;
export const BorderBottomWidth = (width: BorderWidthUnion) => css`
  border-bottom-width: ${mapBorderWidthToRem(width)};
`;
export const BorderLeftWidth = (width: BorderWidthUnion) => css`
  border-left-width: ${mapBorderWidthToRem(width)};
`;
export const BorderRightWidth = (width: BorderWidthUnion) => css`
  border-right-width: ${mapBorderWidthToRem(width)};
`;

export const BorderColor = (color: string) => css`
  border-color: ${color};
`;

export const BorderBottomColor = (color: string) => css`
  border-bottom-color: ${color};
`;

export const BorderTopColor = (color: string) => css`
  border-top-color: ${color};
`;

export const BorderLeftColor = (color: string) => css`
  border-left-color: ${color};
`;

export const BorderRightColor = (color: string) => css`
  border-right-color: ${color};
`;
