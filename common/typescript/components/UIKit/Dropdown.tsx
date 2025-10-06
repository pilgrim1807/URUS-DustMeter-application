/** @jsx jsx */
import { css, jsx, useTheme } from '@emotion/react';
import React, { useMemo, useRef } from 'react';
import { When } from 'react-if';
import { CSSInterpolation } from '@emotion/serialize';
import { useClickOutside } from '@common/typescript/hooks/click_outside';
import { Box } from '../Fragments';
import { Theme } from './interfaces';

type DropdownComponentProps = {
  element: React.ReactNode;
  dropdownVisible: boolean;
  onDropdownVisible: (value: boolean) => void;
  css?: CSSInterpolation;
} & React.ComponentPropsWithoutRef<'div'>;

export const Dropdown = ({
  element,
  dropdownVisible,
  onDropdownVisible,
  children,
  css,
  ...restProps
}: DropdownComponentProps) => {
  const componentRef = useRef(null);
  // TODO: make dropdown stylable
  const theme = useTheme() as Theme;

  useClickOutside(componentRef, () => onDropdownVisible(false));

  const dropdownVariables = useMemo(
    () => ({
      '--dropdown-padding-left': theme.input.paddingLeft,
      '--dropdown-padding-right': theme.input.paddingRight,
      '--dropdown-padding-top': theme.input.paddingTop,
      '--dropdown-padding-bottom': theme.input.paddingBottom,
      '--dropdown-padding-x': theme.input.paddingX,
      '--dropdown-padding-y': theme.input.paddingY,
      '--dropdown-box-shadow': theme.dropdown.boxShadow.map((v) => v.join(' ')).join(','),
      '--dropdown-border-color': theme.dropdown.borderColor,
      '--dropdown-border-radius': theme.dropdown.borderRadius,
      '--dropdown-border-width': theme.dropdown.borderWidth,
      '--dropdown-border-style': theme.dropdown.borderStyle,
      '--dropdown-background-color': theme.dropdown.backgroundColor,
    }),
    [theme]
  );

  return (
    <Box as="div" css={dropdownContainerStyle} style={dropdownVariables as {}} ref={componentRef}>
      <Box as="div" onClick={() => onDropdownVisible(!dropdownVisible)}>
        {element}
      </Box>
      <When condition={dropdownVisible}>
        <Box as="div" css={dropdownStyle} {...restProps}>
          {children}
        </Box>
      </When>
    </Box>
  );
};

const dropdownContainerStyle = css`
  position: relative;
`;

const dropdownStyle = css`
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  box-shadow: var(--dropdown-box-shadow);
  border-radius: var(--dropdown-border-radius, 0);
  border-width: var(--dropdown-border-width, 0);
  border-color: var(--dropdown-border-color, transparent);
  border-style: var(--dropdown-border-style, solid);
  background-color: var(--dropdown-background-color);
  padding-left: var(--dropdown-padding-left, var(--dropdown-padding-x));
  padding-right: var(--dropdown-padding-right, var(--dropdown-padding-x));
  padding-top: var(--dropdown-padding-top, var(--dropdown-padding-y));
  padding-bottom: var(--dropdown-padding-bottom, var(--dropdown-padding-y));
  max-height: 300px;
  overflow-y: scroll;
  z-index: 10;
`;
