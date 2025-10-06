/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo } from 'react';
import { CSSInterpolation } from '@emotion/serialize';
import styled from '@emotion/styled';
import { createSlot } from '@common/typescript/hooks/slot';
import type { PolymorphicComponentProps } from '@common/typescript/typings';
import { InputSizes, Theme } from './interfaces';

type InputProps = {
  type?: 'text' | 'password' | 'email' | 'number' | 'tel' | 'url';
  success?: boolean;
  error?: unknown;
  floating?: boolean;
  block?: boolean;
  icon?: JSX.Element;
  iconPosition?: 'left' | 'right';
  size?: InputSizes;
  css?: CSSInterpolation;
  inputCss?: CSSInterpolation;
  onIconClick?: () => void;
  onClick?: React.MouseEventHandler<HTMLInputElement>;
};

export const InputLeftSlot = createSlot();
export const InputRightSlot = createSlot();

export const Input = <C extends React.ElementType = 'input'>({
  as,
  css: sx,
  inputCss,
  success,
  error,
  floating,
  block,
  size,
  icon,
  iconPosition,
  children,
  onIconClick,
  ...restProps
}: PolymorphicComponentProps<C, InputProps>) => {
  const Component = as || 'input';
  const theme = useTheme() as Theme;
  iconPosition = iconPosition || 'right';

  const inputStyleVariables = useMemo(
    () => ({
      '--input-padding-left': icon && iconPosition === 'left' ? '2rem' : theme.input.paddingLeft,
      '--input-padding-right': icon && iconPosition === 'right' ? '2rem' : theme.input.paddingRight,
      '--input-padding-top': theme.input.paddingTop,
      '--input-padding-bottom': theme.input.paddingBottom,
      '--input-padding-x': theme.input.paddingX,
      '--input-padding-y': theme.input.paddingY,
      '--input-font-size': theme.input.fontSize,
      '--input-font-weight': theme.input.fontWeight,
      '--input-border-color': theme.input.borderColor,
      '--input-border-radius': theme.input.borderRadius,
      '--input-border-width': theme.input.borderWidth,
      '--input-background-color': theme.input.backgroundColor,
      '--input-line-height': theme.input.lineHeight,
      // modifiiers
      '--input-focus-border-color': theme.input.focus.borderColor,
      '--input-focus-border-radius': theme.input.focus.borderRadius,
      '--input-focus-border-width': theme.input.focus.borderWidth,
      '--input-focus-box-shadow-props': theme.input.focus.boxShadowProps,
      '--input-focus-box-shadow-color': theme.input.focus.boxShadowColor,
      '--input-disabled-border-color': theme.input.disabled.borderColor,
      '--input-disabled-border-radius': theme.input.disabled.borderRadius,
      '--input-disabled-border-width': theme.input.disabled.borderWidth,
      '--input-disabled-background-color': theme.input.disabled.backgroundColor,
      // icon
      '--input-icon-color': theme.colors.gray,
      '--input-icon-left-offset': icon && iconPosition === 'left' ? '0.75rem' : 'calc(100% - 1.75rem)',
      '--input-icon-cursor': !!onIconClick && 'pointer',
      ...buildInputCss(theme, { success, error: !!error, floating, block }),
    }),
    [size, theme, iconPosition, success, error, floating, block, onIconClick]
  );

  return (
    <div css={inputWrapperStyle} style={inputStyleVariables as {}}>
      <InputLeftSlot.Renderer childs={children} />
      <InputContainer css={sx}>
        {icon && iconPosition === 'left' && (
          <span css={iconCss} onClick={onIconClick}>
            {icon}
          </span>
        )}
        <Component css={[inputStyle, inputCss]} {...restProps} />
        {icon && iconPosition === 'right' && (
          <span css={iconCss} onClick={onIconClick}>
            {icon}
          </span>
        )}
        {children}
      </InputContainer>
      <InputRightSlot.Renderer childs={children} />
    </div>
  );
};

export const buildInputCss = (
  theme: Theme,
  {
    success,
    error,
    block,
    floating,
  }: {
    success?: boolean;
    error?: boolean;
    block?: boolean;
    floating?: boolean;
  },
  reset?: boolean
) => {
  const floatingStyles = floating
    ? {
        '--input-floating-padding-left': theme.formElement.floatingInput.paddingLeft,
        '--input-floating-padding-right': theme.formElement.floatingInput.paddingRight,
        '--input-floating-padding-top': theme.formElement.floatingInput.paddingTop,
        '--input-floating-padding-bottom': theme.formElement.floatingInput.paddingBottom,
        '--input-floating-padding-x': theme.formElement.floatingInput.paddingX,
        '--input-floating-padding-y': theme.formElement.floatingInput.paddingY,
        '--input-floating-font-size': theme.formElement.floatingInput.fontSize,
        '--input-floating-font-weight': theme.formElement.floatingInput.fontWeight,
        '--input-floating-line-height': theme.formElement.floatingInput.lineHeight,
        '--input-floating-height': theme.formElement.floatingInput.height,
        '--input-floating-label-transform': theme.formElement.floatingLabel.transform,
        '--input-floating-placeholder-color': 'transparent',
      }
    : {};

  const inputSuccessCss = success
    ? {
        '--input-box-shadow-props': theme.formElement.successInput.boxShadowProps,
        '--input-box-shadow-color': theme.formElement.successInput.boxShadowColor,
      }
    : {};

  const inputErrorCss = error
    ? {
        '--input-box-shadow-props': theme.formElement.errorInput.boxShadowProps,
        '--input-box-shadow-color': theme.formElement.errorInput.boxShadowColor,
      }
    : {};

  const inputBlockCss = block
    ? {
        '--input-wrapper-display': 'flex',
        '--input-display': 'block',
        '--input-width': '100%',
      }
    : {};

  const inputResetCss = {};
  reset &&
    !floating &&
    Object.assign(inputResetCss, {
      '--input-floating-padding-left': 'initial',
      '--input-floating-padding-right': 'initial',
      '--input-floating-padding-top': 'initial',
      '--input-floating-padding-bottom': 'initial',
      '--input-floating-padding-x': 'initial',
      '--input-floating-padding-y': 'initial',
      '--input-floating-font-size': 'initial',
      '--input-floating-font-weight': 'initial',
      '--input-floating-line-height': 'initial',
      '--input-floating-height': 'initial',
      '--input-floating-label-transform': 'initial',
    });
  reset &&
    !success &&
    !error &&
    Object.assign(inputResetCss, {
      '--input-box-shadow-props': 'none',
      '--input-box-shadow-color': 'transparent',
    });
  reset &&
    !block &&
    Object.assign(inputResetCss, {
      '--input-wrapper-display': 'inline-flex',
      '--input-display': 'inline-block',
      '--input-width': 'auto',
    });

  return {
    ...inputBlockCss,
    ...inputSuccessCss,
    ...inputErrorCss,
    ...floatingStyles,
    ...inputResetCss,
  };
};

export const InputContainer = styled.div`
  position: relative;
  display: var(--input-display, inline-block);
  width: var(--input-width, auto);

  > label {
    position: absolute;
    top: 0;
    left: 0;
    height: 100%;
    line-height: 1.5;
    padding-left: var(--input-padding-left, var(--input-padding-x));
    padding-right: var(--input-padding-right, var(--input-padding-x));
    padding-top: var(--input-padding-top, var(--input-padding-y));
    padding-bottom: var(--input-padding-bottom, var(--input-padding-y));
    font-size: var(--input-font-size);
    pointer-events: none;
    border: 1px solid transparent;
    transform-origin: 0 0;
    transition: opacity 0.1s ease-in-out, transform 0.1s ease-in-out;
  }

  > input::placeholder,
  > textarea::placeholder {
    color: var(--input-floating-placeholder-color, var(--input-placeholder-color));
  }

  > input:focus,
  > textarea:focus {
    padding-left: var(
      --input-floating-padding-left,
      var(--input-floating-padding-x, var(--input-padding-left, var(--input-padding-x)))
    );
    padding-right: var(
      --input-floating-padding-right,
      var(--input-floating-padding-x, var(--input-padding-right, var(--input-padding-x)))
    );
    padding-top: var(
      --input-floating-padding-top,
      var(--input-floating-padding-y, var(--input-padding-top, var(--input-padding-y)))
    );
    padding-bottom: var(
      --input-floating-padding-bottom,
      var(--input-floating-padding-y, var(--input-padding-bottom, var(--input-padding-y)))
    );
    font-weight: var(--input-floating-font-weight, var(--input-font-weight));
    font-size: var(--input-floating-font-size, var(--input-font-size));
    line-height: var(--input-floating-line-height, var(--input-line-height));
    height: var(--input-floating-height, var(--input-height));
  }

  > input:not(:placeholder-shown),
  > textarea:not(:placeholder-shown) {
    padding-left: var(
      --input-floating-padding-left,
      var(--input-floating-padding-x, var(--input-padding-left, var(--input-padding-x)))
    );
    padding-right: var(
      --input-floating-padding-right,
      var(--input-floating-padding-x, var(--input-padding-right, var(--input-padding-x)))
    );
    padding-top: var(
      --input-floating-padding-top,
      var(--input-floating-padding-y, var(--input-padding-top, var(--input-padding-y)))
    );
    padding-bottom: var(
      --input-floating-padding-bottom,
      var(--input-floating-padding-y, var(--input-padding-bottom, var(--input-padding-y)))
    );
    font-weight: var(--input-floating-font-weight, var(--input-font-weight));
    font-size: var(--input-floating-font-size, var(--input-font-size));
    line-height: var(--input-floating-line-height, var(--input-line-height));
    height: var(--input-floating-height, var(--input-height));
  }

  > input:not(:placeholder-shown) ~ label,
  > textarea:not(:placeholder-shown) ~ label {
    opacity: 0.65;
    transform: var(--input-floating-label-transform);
  }

  :focus-within > label {
    opacity: 0.65;
    transform: var(--input-floating-label-transform);
  }
`;

const inputWrapperStyle = css`
  display: var(--input-wrapper-display, inline-flex);
`;

const inputStyle = css`
  display: var(--input-display, inline-block);
  width: var(--input-width, auto);
  outline: none;
  border-style: solid;
  border-color: var(--input-border-color);
  border-radius: var(--input-border-radius);
  border-width: var(--input-border-width);
  background-color: var(--input-background-color);
  padding-left: var(--input-padding-left, var(--input-padding-x));
  padding-right: var(--input-padding-right, var(--input-padding-x));
  padding-top: var(--input-padding-top, var(--input-padding-y));
  padding-bottom: var(--input-padding-bottom, var(--input-padding-y));
  font-size: var(--input-font-size);
  font-weight: var(--input-font-weight);
  line-height: var(--input-line-height);
  height: var(--input-height);
  box-shadow: var(--input-box-shadow-props) var(--input-box-shadow-color);

  + span {
    padding-right: 2rem;
  }

  &:focus {
    border-color: var(--input-focus-border-color, var(--input-border-color));
    border-radius: var(--input-focus-border-radius, var(--input-border-radius));
    border-width: var(--input-focus-border-width, var(--input-border-width));
    box-shadow: var(--input-focus-box-shadow-props, var(--input-box-shadow-props))
      var(--input-focus-box-shadow-color, var(--input-box-shadow-color));
  }

  &:disabled {
    background-color: var(--input-disabled-background-color, var(--input-background-color));
    border-color: var(--input-disabled-border-color, var(--input-border-color));
    border-radius: var(--input-disabled-border-radius, var(--input-border-radius));
    border-width: var(--input-disabled-border-width, var(--input-border-width));
  }
`;

const iconCss = css`
  position: absolute;
  transform: translate(0, -50%);
  stroke: var(--input-icon-color);
  line-height: 1;
  top: 50%;
  left: var(--input-icon-left-offset, none);
  cursor: var(--input-icon-cursor, default);

  > svg {
    width: 1rem;
    height: 1rem;
  }

  + input {
    padding-left: 2rem;
  }
`;
