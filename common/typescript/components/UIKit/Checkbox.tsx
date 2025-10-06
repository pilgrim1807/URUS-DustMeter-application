/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo } from 'react';
import { tint } from 'polished';
import { PolymorphicComponentProps } from '@common/typescript/typings';
import { Check } from '../Icon';
import { Theme } from './interfaces';

type CheckboxComponentProps = {
  type?: 'checkbox' | 'radio';
} & React.ComponentPropsWithoutRef<'input'>;

export const Checkbox = <C extends React.ElementType = 'input'>({
  as,
  type,
  children,
  ...restProps
}: PolymorphicComponentProps<C, CheckboxComponentProps>) => {
  const Component = as || 'input';
  const theme = useTheme() as Theme;
  type = type || 'checkbox';

  const variables = useMemo(
    () => ({
      '--checkbox-width': theme.checkbox.width,
      '--checkbox-height': theme.checkbox.height,
      '--checkbox-background-color': theme.checkbox.backgroundColor,
      '--checkbox-border-radius': type === 'checkbox' ? theme.checkbox.borderRadius : '100%',
      '--checkbox-border-width': theme.checkbox.borderWidth,
      '--checkbox-border-color': theme.checkbox.borderColor,
      '--checkbox-border-style': theme.checkbox.borderStyle,
      '--checkbox-margin-right': theme.checkbox.marginRight,
      '--checkbox-checked-background-color': theme.checkbox.checked.backgroundColor,
      '--checkbox-checked-border-radius': type === 'checkbox' ? theme.checkbox.checked.borderRadius : '100%',
      '--checkbox-checked-border-width': theme.checkbox.checked.borderWidth,
      '--checkbox-checked-border-color': theme.checkbox.checked.borderColor,
      '--checkbox-checked-border-style': theme.checkbox.checked.borderStyle,
      '--checkbox-checked-icon-color': theme.checkbox.checked.iconColor,
      '--checkbox-disabled-background-color': theme.checkbox.disabled.backgroundColor,
      '--checkbox-disabled-border-radius': type === 'checkbox' ? theme.checkbox.disabled.borderRadius : '100%',
      '--checkbox-disabled-border-width': theme.checkbox.disabled.borderWidth,
      '--checkbox-disabled-border-color': theme.checkbox.disabled.borderColor,
      '--checkbox-disabled-border-style': theme.checkbox.disabled.borderStyle,
      '--checkbox-focus-box-shadow': tint(0.7, theme.checkbox.checked.backgroundColor),
      '--checkbox-icon-size': theme.checkbox.iconSize,
    }),
    [theme, type]
  );

  return (
    <div css={checkboxContainerStyle} style={variables as {}}>
      <Component css={hiddenCheckboxStyle} type={type} {...restProps} />
      <div css={styledCheckboxStyle}>{type === 'checkbox' ? <Check /> : <span />}</div>
    </div>
  );
};

export const Radio = <C extends React.ElementType = 'input'>(props: PolymorphicComponentProps<C, CheckboxComponentProps>) => {
  return <Checkbox {...props} type="radio" />;
};

const checkboxContainerStyle = css`
  position: relative;
  display: inline-block;
  vertical-align: middle;
`;

const hiddenCheckboxStyle = css`
  border: 0;
  clip: rect(0 0 0 0);
  clippath: inset(50%);
  height: 1px;
  margin: -1px;
  overflow: hidden;
  padding: 0;
  position: absolute;
  white-space: nowrap;
  width: 1px;
`;

const styledCheckboxStyle = css`
  position: relative;
  display: inline-flex;
  justify-content: center;
  align-items: center;
  line-height: 1;
  width: var(--checkbox-width);
  height: var(--checkbox-height);
  background: var(--checkbox-background-color);
  border-radius: var(--checkbox-border-radius);
  border-width: var(--checkbox-border-width);
  border-color: var(--checkbox-border-color);
  border-style: var(--checkbox-border-style);
  margin-right: var(--checkbox-margin-right);
  transition: all 150ms;

  svg {
    visibility: hidden;
    stroke: var(--checkbox-checked-icon-color);
    width: var(--checkbox-icon-size);
    height: var(--checkbox-icon-size);
  }

  input:focus + & {
    box-shadow: 0 0 0 0.2rem var(--checkbox-focus-box-shadow);
  }

  input:checked + & {
    background: var(--checkbox-checked-background-color, var(--checkbox-background-color));
    border-radius: var(--checkbox-checked-border-radius, var(--checkbox-border-radius));
    border-width: var(--checkbox-checked-border-width, var(--checkbox-border-width));
    border-color: var(--checkbox-checked-border-color, var(--checkbox-border-color));
    border-style: var(--checkbox-checked-border-style, var(--checkbox-border-style));

    svg {
      visibility: visible;
    }
  }

  input:disabled + & {
    background: var(--checkbox-disabled-background-color, var(--checkbox-background-color));
    border-radius: var(--checkbox-disabled-border-radius, var(--checkbox-border-radius));
    border-width: var(--checkbox-disabled-border-width, var(--checkbox-border-width));
    border-color: var(--checkbox-disabled-border-color, var(--checkbox-border-color));
    border-style: var(--checkbox-disabled-border-style, var(--checkbox-border-style));
  }

  &[type='radio'] {
    span {
      display: block;
      position: absolute;
      top: 50%;
      left: 50%;
      width: 50%;
      height: 50%;
      transform: translate(-50%, -50%);
      background: var(--checkbox-checked-icon-color);
      border-radius: 100%;
    }
  }
`;
