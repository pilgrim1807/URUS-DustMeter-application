/** @jsx jsx */
import { css, jsx } from '@emotion/react';
import { CSSInterpolation } from '@emotion/serialize';

type CursorType = 'default' | 'text' | 'move' | 'crosshair' | 'wait' | 'help' | 'pointer' | 'progress' | string;
type DisplayUnion =
  'block'
  | 'inline-block'
  | 'inline'
  | 'flex'
  | 'inline-flex'
  | 'table'
  | 'table-cell'
  | 'table-row'
  | 'table-row-group'
  | 'table-header-group'
  | 'table-footer-group'
  | 'table-caption'
  | 'none'
  | 'initial'
  | 'inherit';
type PositionUnion = 'static' | 'relative' | 'absolute' | 'fixed' | 'sticky';
type ShiftUnion = 'top' | 'right' | 'bottom' | 'left';
type WhiteSpaceUnion = 'normal' | 'nowrap' | 'pre' | 'pre-line' | 'pre-wrap';
type OverflowUnion = 'visible' | 'hidden' | 'scroll' | 'auto' | 'inherit' | 'initial' | 'unset';

export const WhiteSpace = (type: WhiteSpaceUnion) => css`
  white-space: ${type};
`;

export const Cursor = (type: CursorType) => css`
  cursor: ${type};
`;

export const MaxWidth = (size: string) => css`
  max-width: ${size};
`;

export const Width = (size: string) => css`
  width: ${size};
`;

export const Height = (size: string) => css`
  height: ${size};
`;

export const MaxHeight = (size: string) => css`
  max-height: ${size};
`;

export const MinHeight = (size: string) => css`
  min-height: ${size};
`;

export const Position = (type: PositionUnion) => css`
  position: ${type};
`;

export const PositionAbsolute = () => Position('absolute');
export const PositionRelative = () => Position('relative');
export const PositionFixed = () => Position('fixed');
export const PositionSticky = () => Position('sticky');
export const PositionStatic = () => Position('static');

export const ZIndex = (size: string) => css`
  z-index: ${size};
`;

export const TextIndent = (size: string) => css`
  text-indent: ${size};
`;

export const Shift = (type: ShiftUnion, size: string) => css`
  ${type}: ${size};
`;

export const ShiftTop = (size: string) => Shift('top', size);
export const ShiftRight = (size: string) => Shift('right', size);
export const ShiftBottom = (size: string) => Shift('bottom', size);
export const ShiftLeft = (size: string) => Shift('left', size);

// TODO: add more details
export const Transform = (type: string) => css`
  transform: ${type};
`;

export const ButtonReset = () => css`
  background: none;
  border: 0;
  padding: 0;
  text-transform: none;
  -webkit-appearance: button;
`;

export const Fit = () => css`
  width: 100%;
  height: 100%;
`;

export const OverflowX = (type: OverflowUnion) => css`
  overflow-x: ${type};
`;
export const OverflowY = (type: OverflowUnion) => css`
  overflow-y: ${type};
`;
export const Overflow = (type: OverflowUnion) => css`
  overflow: ${type};
`;
export const OverflowHidden = () => Overflow('hidden');


// TODO: add more details
export const BoxShadow = (size: string) => css`
  box-shadow: ${size};
`;

export const Hover = (style: CSSInterpolation) => css`
  &:hover {
    ${style};
  }
`;

export const Focus = (style: CSSInterpolation) => css`
  &:focus {
    ${style};
  }
`;

export const Opacity = (size: number) => css`
  opacity: ${size};
`;

export const Display = (type: DisplayUnion) => css`
  display: ${type};
`;
export const DisplayBlock = () => Display('block');
export const DisplayInlineBlock = () => Display('inline-block');
export const DisplayInline = () => Display('inline');
export const DisplayFlex = () => Display('flex');
export const DisplayInlineFlex = () => Display('inline-flex');
export const DisplayTable = () => Display('table');
export const DisplayTableCell = () => Display('table-cell');
export const DisplayTableRow = () => Display('table-row');
export const DisplayTableRowGroup = () => Display('table-row-group');
export const DisplayTableHeaderGroup = () => Display('table-header-group');
export const DisplayTableFooterGroup = () => Display('table-footer-group');
export const DisplayTableCaption = () => Display('table-caption');
export const DisplayNone = () => Display('none');
export const DisplayInitial = () => Display('initial');
export const DisplayInherit = () => Display('inherit');
