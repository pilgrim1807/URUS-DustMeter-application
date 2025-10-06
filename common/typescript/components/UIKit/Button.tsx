/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import { darken, desaturate, readableColor, tint } from 'polished';
import { PolymorphicComponentPropsWithRef, PolymorphicRef } from '@common/typescript/typings';
import { ButtonSizes, ButtonVariants, Theme } from './interfaces';

type ButtonProps<I extends JSX.Element> = {
  css?: CSSInterpolation;
  variant?: ButtonVariants;
  block?: boolean;
  outline?: boolean;
  flat?: boolean;
  disabled?: boolean;
  size?: ButtonSizes;
  type?: 'button' | 'submit' | 'reset';
  icon?: I;
  iconPosition?: I extends JSX.Element ? 'left' | 'right' : never;
  children?: React.ReactNode;
};

type ButtonComponentProps<C extends React.ElementType, I extends JSX.Element> = PolymorphicComponentPropsWithRef<
  C,
  ButtonProps<I>
  >;
type ButtonComponent = <I extends JSX.Element, C extends React.ElementType = 'button'>(
  props: ButtonComponentProps<C, I>
) => React.ReactElement | null;

type IconButtonComponentProps<C extends React.ElementType, I extends JSX.Element> = PolymorphicComponentPropsWithRef<
  C,
  Omit<ButtonProps<I>, 'iconPosition'>
  >;
type IconButtonComponent = <I extends JSX.Element, C extends React.ElementType = 'button'>(
  props: IconButtonComponentProps<C, I>
) => React.ReactElement | null;

export const Button: ButtonComponent = React.forwardRef(
  <I extends JSX.Element, C extends React.ElementType = 'button'>(
    {
      as,
      variant,
      block,
      outline,
      flat,
      size,
      icon,
      iconPosition,
      children,
      css: sx,
      ...restProps
    }: ButtonComponentProps<C, I>,
    ref?: PolymorphicRef<C>
  ) => {
    const Component = as || 'button';
    const theme = useTheme() as Theme;
    const variantTheme = variant ? theme.button.variants?.[variant || 'primary'] : {};
    const combined = {...theme.button, ...variantTheme || {}};
    const color = theme.colors[variant || 'primary'] || variantTheme?.color || 'white';
    const positionOfIcon: 'left' | 'right' = iconPosition || 'left';

    const variables = useMemo(
      () => ({
        '--button-padding-y': size ? combined[size].paddingY || combined.paddingY : combined.paddingY,
        '--button-padding-x': size ? combined[size].paddingX || combined.paddingX : combined.paddingX,
        '--button-font-size': size ? combined[size].fontSize || combined.fontSize : combined.fontSize,
        '--button-font-weight': size ? combined[size].fontWeight || combined.fontWeight : combined.fontWeight,
        '--button-line-height': size ? combined[size].lineHeight || combined.lineHeight : combined.lineHeight,
        '--button-border-radius': size
          ? combined[size].borderRadius || combined.borderRadius
          : combined.borderRadius,
        '--button-border-width': size ? combined[size].borderWidth || combined.borderWidth : combined.borderWidth,
        '--button-box-shadow': tint(0.7, color),
        '--button-icon-width': size ? theme.iconButton[size].width || theme.iconButton.width : theme.iconButton.width,
        '--button-icon-height': size ? theme.iconButton[size].height || theme.iconButton.height : theme.iconButton.height,
        '--button-default-color': theme.colors.lightGray,
        '--button-color': color,
        '--button-readable-color': readableColor(color),
        '--button-hover-background-color': desaturate(0.1, darken(0.05, color)),
        '--button-disabled-background-color': desaturate(0.3, tint(0.3, color)),
        '--button-focus-shadow-color': tint(0.7, color),
      }),
      [theme, color]
    );

    const button = buttonStyle;
    const buttonVariant = useMemo(() => buttonVariantStyle, [theme, color]);
    const buttonOutline = useMemo(() => outline && buttonOutlineStyle, [outline, theme, color]);
    const buttonFlat = useMemo(() => flat && buttonFlatStyle, [flat, theme, color]);
    const buttonBlock = useMemo(() => block && buttonBlockStyle, [block]);

    const leftIconCss = useMemo(
      () => css`
        line-height: 1;
        margin-right: ${theme.button.iconMargin};
      `,
      [theme]
    );

    const rightIconCss = useMemo(
      () => css`
        line-height: 1;
        margin-left: ${theme.button.iconMargin};
      `,
      [theme]
    );

    return (
      <Component
        ref={ref}
        css={[
          button,
          buttonVariant,
          buttonOutline,
          buttonFlat,
          buttonBlock,
          variantTheme?.custom || '',
          theme.button.custom || {},
          sx,
        ]}
        style={variables as {}}
        {...restProps}
      >
        {icon && positionOfIcon === 'left' && <span css={leftIconCss}>{icon}</span>}
        {children}
        {icon && positionOfIcon === 'right' && <span css={rightIconCss}>{icon}</span>}
      </Component>
    );
  }
);

export const IconButton: IconButtonComponent = React.forwardRef(
  <I extends JSX.Element, C extends React.ElementType = 'button'>(
    {
      as,
      variant,
      block,
      outline,
      flat,
      size,
      icon,
      children,
      css: sx,
      ...restProps
    }: IconButtonComponentProps<C, I>,
    ref?: PolymorphicRef<C>
  ) => {
    const Component = as || 'button';
    const theme = useTheme() as Theme;
    const variantTheme = variant ? theme.iconButton.variants?.[variant || 'primary'] : {};
    const combined = {...theme.iconButton, ...variantTheme || {}};
    const color = theme.colors[variant || 'primary'] || variantTheme?.color || 'white';

    const variables = useMemo(
      () => ({
        '--button-padding-y': size ? combined[size].paddingY || combined.paddingY : combined.paddingY,
        '--button-padding-x': size ? combined[size].paddingX || combined.paddingX : combined.paddingX,
        '--button-border-radius': size
          ? combined[size].borderRadius || combined.borderRadius
          : combined.borderRadius,
        '--button-border-width': size
          ? combined[size].borderWidth || combined.borderWidth
          : combined.borderWidth,
        '--button-box-shadow': tint(0.7, color),
        '--button-icon-width': size ? theme.iconButton[size].width || theme.iconButton.width : theme.iconButton.width,
        '--button-icon-height': size ? theme.iconButton[size].height || theme.iconButton.height : theme.iconButton.height,
        '--button-default-color': theme.colors.lightGray,
        '--button-color': color,
        '--button-readable-color': readableColor(color),
        '--button-hover-background-color': desaturate(0.1, darken(0.05, color)),
        '--button-disabled-background-color': desaturate(0.2, tint(0.2, color)),
        '--button-focus-shadow-color': tint(0.7, color),
      }),
      [theme, color]
    );

    const button = iconButtonStyle;
    const buttonVariant = useMemo(() => buttonVariantStyle, [theme, color]);
    const buttonOutline = useMemo(() => outline && buttonOutlineStyle, [outline, theme, color]);
    const buttonFlat = useMemo(() => flat && buttonFlatStyle, [flat, theme, color]);
    const buttonBlock = useMemo(() => block && buttonBlockStyle, [block]);

    return (
      <Component
        ref={ref}
        css={[
          button,
          buttonVariant,
          buttonOutline,
          buttonFlat,
          buttonBlock,
          variantTheme?.custom || '',
          theme.iconButton.custom || {},
          sx,
        ]}
        style={variables as {}}
        {...restProps}
      >
        {icon}
      </Component>
    );
  }
);

const buttonStyle = css`
  border: none;
  border-style: solid;
  display: inline-flex;
  align-items: center;
  white-space: nowrap;
  padding: var(--button-padding-y) var(--button-padding-x);
  font-size: var(--button-font-size);
  font-weight: var(--button-font-weight);
  line-height: var(--button-line-height);
  border-top-left-radius: var(--button-border-radius);
  border-top-right-radius: var(--button-border-radius);
  border-bottom-left-radius: var(--button-border-radius);
  border-bottom-right-radius: var(--button-border-radius);
  border-top-width: var(--button-border-width);
  border-right-width: var(--button-border-width);
  border-bottom-width: var(--button-border-width);
  border-left-width: var(--button-border-width);
  cursor: pointer;
  transition: color 0.15s ease-in-out, background-color 0.15s ease-in-out, border-color 0.15s ease-in-out,
    box-shadow 0.15s ease-in-out;
  box-shadow: 0 0 0 0 var(--button-box-shadow);

  svg {
    width: var(--button-icon-width);
    height: var(--button-icon-height);
  }
`;

const buttonVariantStyle = css`
  background-color: var(--button-color);
  color: var(--button-readable-color);
  border-color: var(--button-color);

  svg {
    stroke: var(--button-readable-color);
  }

  &:hover {
    background-color: var(--button-hover-background-color);
  }

  &:focus {
    box-shadow: 0 0 0 0.2rem var(--button-focus-shadow-color);
  }

  &:disabled {
    background-color: var(--button-disabled-background-color);
    cursor: default;
  }
`;

const buttonOutlineStyle = css`
  background-color: transparent;
  color: var(--button-color);
  border-color: var(--button-color);

  svg {
    stroke: var(--button-color); !important;
  }

  &:hover {
    background-color: var(--button-color);
    color: var(--button-readable-color);

    svg {
      color: var(--button-readable-color) !important;
    }
  }

  &:focus {
    box-shadow: 0 0 0 0.2rem var(--button-focus-shadow-color);
  }

  &:disabled {
    color: var(--button-disabled-background-color);
    border-color: var(--button-disabled-background-color);
  }
`;

const buttonFlatStyle = css`
  border-color: transparent !important;
  background-color: transparent !important;
  color: var(--button-default-color);

  svg {
    stroke: var(--button-default-color) !important;
  }

  &:hover {
    color: var(--button-color);

    svg {
      stroke: var(--button-color) !important;
    }
  }

  &:focus {
    color: var(--button-color);
    box-shadow: none;

    svg {
      stroke: var(--button-color) !important;
    }
  }

  &:disabled {
    color: var(--button-disabled-background-color);
  }
`;

const buttonBlockStyle = css`
  display: flex;
  width: 100%;
  justify-content: center;
`;

const iconButtonStyle = css`
  border: none;
  border-style: solid;
  display: inline-flex;
  align-items: center;
  padding: var(--button-padding-y) var(--button-padding-x);
  border-top-left-radius: var(--button-border-radius);
  border-top-right-radius: var(--button-border-radius);
  border-bottom-left-radius: var(--button-border-radius);
  border-bottom-right-radius: var(--button-border-radius);
  border-top-width: var(--button-border-width);
  border-right-width: var(--button-border-width);
  border-bottom-width: var(--button-border-width);
  border-left-width: var(--button-border-width);
  cursor: pointer;
  transition: color 0.15s ease-in-out, background-color 0.15s ease-in-out, border-color 0.15s ease-in-out,
    box-shadow 0.15s ease-in-out;
  box-shadow: 0 0 0 0 var(--button-box-shadow);

  svg {
    width: var(--button-icon-width);
    height: var(--button-icon-height);
  }
`;
