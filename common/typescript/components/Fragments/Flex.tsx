/** @jsx jsx */
import { css, jsx } from '@emotion/react';
import React, { useMemo } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import type { PolymorphicComponentPropsWithRef, PolymorphicRef } from '@common/typescript/typings';

type DisplayFlex = 'flex' | 'inline-flex';
type Direction = 'row' | 'row-reverse' | 'column' | 'column-reverse';
type Wrap = 'nowrap' | 'wrap' | 'wrap-reverse';
type JustifyContent = 'flex-start' | 'flex-end' | 'center' | 'space-between' | 'space-around';
type AlignItems = 'flex-start' | 'flex-end' | 'center' | 'baseline' | 'stretch' | 'start' | 'end'
type AlignContent = 'flex-start' | 'flex-end' | 'center' | 'space-between' | 'space-around' | 'stretch';
type AlignSelf = 'auto' | 'flex-start' | 'flex-end' | 'center' | 'baseline' | 'stretch';

type ContainerProps = {
  css?: CSSInterpolation;
  inline?: boolean;
  direction?: Direction;
  wrap?: Wrap;
  justifyContent?: JustifyContent;
  alignItems?: AlignItems;
  alignContent?: AlignContent;
  children?: React.ReactNode;
};

type FlexProps<C extends React.ElementType> = PolymorphicComponentPropsWithRef<C, ContainerProps>;
type FlexComponent = <C extends React.ElementType = 'div'>(props: FlexProps<C>) => React.ReactElement | null;

type ItemProps = {
  css?: CSSInterpolation;
  alignSelf?: AlignSelf;
  order?: number;
  grow?: number;
  shrink?: number;
  basis?: number | string;
  children?: React.ReactNode;
};

type FlexItemProps<C extends React.ElementType> = PolymorphicComponentPropsWithRef<C, ItemProps>;
type FlexItemComponent = <C extends React.ElementType = 'div'>(props: FlexItemProps<C>) => React.ReactElement | null;

export const FlexContainer = (display: DisplayFlex = 'flex') => css`
  display: ${display == 'flex' ? 'flex' : 'inline-flex'};
`;

export const FlexDirection = (direction: Direction) => css`
  flex-direction: ${direction};
`;

export const FlexWrap = (wrap: Wrap = 'wrap') => css`
  flex-wrap: ${wrap};
`;

export const JustifyContent = (justify: JustifyContent) => css`
  justify-content: ${justify};
`;
export const JustifyStart = () => JustifyContent('flex-start');
export const JustifyEnd = () => JustifyContent('flex-end');
export const JustifyCenter = () => JustifyContent('center');
export const JustifySpaceBetween = () => JustifyContent('space-between');
export const JustifySpaceAround = () => JustifyContent('space-around');

export const AlignItems = (align: AlignItems) => css`
  align-items: ${align};
`;
export const AlignStart = () => AlignItems('flex-start');
export const AlignEnd = () => AlignItems('flex-end');
export const AlignCenter = () => AlignItems('center');
export const AlignBaseline = () => AlignItems('baseline');
export const AlignStretch = () => AlignItems('stretch');

export const AlignContent = (align: AlignContent) => css`
  align-content: ${align};
`;
export const AlignContentStart = () => AlignContent('flex-start');
export const AlignContentEnd = () => AlignContent('flex-end');
export const AlignContentCenter = () => AlignContent('center');
export const AlignContentSpaceBetween = () => AlignContent('space-between');
export const AlignContentSpaceAround = () => AlignContent('space-around');
export const AlignContentStretch = () => AlignContent('stretch');

export const FlexOrder = (order: number) => css`
  order: ${order};
`;

export const FlexGrow = (grow: number) => css`
  flex-grow: ${grow};
`;

export const FlexShrink = (shrink: number) => css`
  flex-shrink: ${shrink};
`;

export const FlexBasis = (basis: number | string) => css`
  flex-basis: ${basis};
`;

export const AlignSelf = (align: AlignSelf) => css`
  align-self: ${align};
`;
export const AlignSelfAuto = () => AlignSelf('auto');
export const AlignSelfStart = () => AlignSelf('flex-start');
export const AlignSelfEnd = () => AlignSelf('flex-end');
export const AlignSelfCenter = () => AlignSelf('center');
export const AlignSelfBaseline = () => AlignSelf('baseline');
export const AlignSelfStretch = () => AlignSelf('stretch');

export const Flex: FlexComponent = React.forwardRef(
  <C extends React.ElementType = 'div'>(
    { as, css, inline, direction, wrap, justifyContent, alignItems, alignContent, children, ...restProps }: FlexProps<C>,
    ref?: PolymorphicRef<C>
  ) => {
    const Component = as || 'div';

    const containerCss = useMemo(() => (inline ? FlexContainer('inline-flex') : FlexContainer('flex')), [inline]);
    const directionCss = useMemo(() => direction && FlexDirection(direction), [direction]);
    const wrapCss = useMemo(() => wrap && FlexWrap(wrap), [wrap]);
    const justifyContentCss = useMemo(() => justifyContent && JustifyContent(justifyContent), [justifyContent]);
    const alignItemsCss = useMemo(() => alignItems && AlignItems(alignItems), [alignItems]);
    const alignContentCss = useMemo(() => alignContent && AlignContent(alignContent), [alignContent]);

    return (
      <Component
        css={[containerCss, directionCss, wrapCss, justifyContentCss, alignItemsCss, alignContentCss, css]}
        ref={ref}
        {...restProps}
      >
        {children}
      </Component>
    );
  }
);

export const FlexItem: FlexItemComponent = React.forwardRef(
  <C extends React.ElementType = 'div'>(
    { as, css, alignSelf, order, grow, shrink, basis, children, ...restProps }: FlexItemProps<C>,
    ref?: PolymorphicRef<C>
  ) => {
    const Component = as || 'div';

    const alignSelfCss = useMemo(() => alignSelf && AlignSelf(alignSelf), [alignSelf]);
    const orderCss = useMemo(() => order && FlexOrder(order), [order]);
    const growCss = useMemo(() => grow && FlexGrow(grow), [grow]);
    const shrinkCss = useMemo(() => shrink && FlexShrink(shrink), [shrink]);
    const basisCss = useMemo(() => basis && FlexBasis(basis), [basis]);

    return (
      <Component css={[alignSelfCss, orderCss, growCss, shrinkCss, basisCss, css]} ref={ref} {...restProps}>
        {children}
      </Component>
    );
  }
);
