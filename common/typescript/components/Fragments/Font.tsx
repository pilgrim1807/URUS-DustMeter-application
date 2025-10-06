/** @jsx jsx */
import { css, jsx } from '@emotion/react';

type FontSizeUnion = 0 | 1 | 2 | 3 | 4 | 5 | 6 | string;
type FontWeightUnion =
  | 'normal'
  | 'bold'
  | 'bolder'
  | 'lighter'
  | '100'
  | '200'
  | '300'
  | '400'
  | '500'
  | '600'
  | '700'
  | '800'
  | '900'
  | '950';
type TextTransformUnion = 'none' | 'capitalize' | 'uppercase' | 'lowercase';
type TextOverflowUnion = 'clip' | 'ellipsis';

const baseFontSize = 1;
const mapFontSizeToRem = (size: FontSizeUnion) => {
  switch (size) {
    case 0:
      return '0rem';
    case 1:
      return `${baseFontSize * 0.75}rem`;
    case 2:
      return `${baseFontSize}rem`;
    case 3:
      return `${baseFontSize * 1.25}rem`;
    case 4:
      return `${baseFontSize * 1.5}rem`;
    case 5:
      return `${baseFontSize * 1.75}rem`;
    case 6:
      return `${baseFontSize * 2.5}rem`;
    default:
      return size;
  }
};

export const FontSize = (size: FontSizeUnion) => css`
  font-size: ${mapFontSizeToRem(size)};
`;

export const TextOverflow = (overflow: TextOverflowUnion) => css`
  text-overflow: ${overflow};
`;

export const FontWeight = (weight: FontWeightUnion) => css`
  font-weight: ${weight};
`;
export const FontNormal = () => FontWeight('400');
export const FontThin = () => FontWeight('100');
export const FontExtraLight = () => FontWeight('200');
export const FontLight = () => FontWeight('300');
export const FontMedium = () => FontWeight('400');
export const FontSemiBold = () => FontWeight('500');
export const FontBold = () => FontWeight('600');
export const FontExtraBold = () => FontWeight('800');
export const FontBlack = () => FontWeight('900');
export const FontExtraBlack = () => FontWeight('950');
export const FontLighter = () => FontWeight('lighter');
export const FontBolder = () => FontWeight('bolder');

export const TextTransform = (transform: TextTransformUnion) => css`
  text-transform: ${transform};
`;
export const TextCapitalize = () => TextTransform('capitalize');
export const TextUppercase = () => TextTransform('uppercase');
export const TextLowercase = () => TextTransform('lowercase');
export const TextNone = () => TextTransform('none');

export const LineHeight = (lineHeight: number | string) => css`
  line-height: ${lineHeight};
`;
