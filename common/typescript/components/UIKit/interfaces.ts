import { CSSInterpolation } from '@emotion/serialize';
import {
  ButtonSizes as CustomButtonSizes,
  ButtonVariants as CustomButtonVariants,
  Colors as CustomColors,
  InputSizes as CustomInputSizes,
  InputVariants as CustomInputVariants,
  Theme as CustomTheme,
} from './types';

export type Colors = {
  primary: string;
  secondary: string;
  success: string;
  warning: string;
  danger: string;
  info: string;
  dark: string;
  gray: string;
  lightGray: string;
  light: string;
  white: string;
  black: string;
  tab: string;
  tabActive: string;
} & CustomColors;

export type ButtonSizes = 'sm' | 'lg' | keyof CustomButtonSizes;
export type InputSizes = 'sm' | 'lg' | keyof CustomInputSizes;
export type InputVariants = 'success' | 'danger' | keyof CustomInputVariants;
export type ButtonVariants = keyof Colors | keyof CustomButtonVariants;

export type Theme = {
  colors: Colors;
  button: ButtonSizeProps<BorderProps & PaddingProps & FontProps & Variant> & {
    iconMargin: string;
    variants?: {
      [K in ButtonVariants]?: Partial<
        ButtonSizeProps<BorderProps & PaddingProps & FontProps & Variant> & {
          color: string;
        }
      >;
    };
  };
  iconButton: ButtonSizeProps<BorderProps & PaddingProps & Variant & Height & Width> & {
    variants?: {
      [K in ButtonVariants]?: Partial<
        ButtonSizeProps<BorderProps & PaddingProps & FontProps & Variant> & {
          color: string;
        }
      >;
    };
  };
  input: InputSizeProps<BorderProps & PaddingProps & FontProps & Height & Variant> & {
    borderColor: string;
    backgroundColor: string;
    disabled: BorderProps & {
      borderColor: string;
      backgroundColor: string;
    };
    focus: BorderProps & {
      borderColor: string; // could be a color of formGroup variant
      boxShadowProps: string;
      boxShadowColor: string; // could be a color of formGroup variant
    };
    variants?: {
      [K in InputVariants]?: Partial<InputSizeProps<BorderProps & PaddingProps & FontProps & Height & Variant>>;
    };
  };
  label: FontProps &
    Variant & {
      marginBottom: string;
      color?: string; // default: colors.dark
    };
  inputFeedback: FontProps &
    Variant & {
      marginTop: string;
      color?: string; // default: colors.secondary, or colors.success / colors.danger for formGroup variant
    };
  formElement: Variant & {
    marginBottom: string;
    successInput: BorderProps & {
      borderColor: string;
      boxShadowProps: string;
      boxShadowColor: string;
    };
    errorInput: BorderProps & {
      borderColor: string;
      boxShadowProps: string;
      boxShadowColor: string;
    };
    floatingInput: PaddingProps & FontProps & Height;
    floatingLabel: {
      transform: string;
    };
  };
  card: PaddingProps &
    Variant & {
      borderRadius: string;
      backgroundColor: string;
    };
  checkbox: Width &
    Height &
    Variant &
    BorderProps & {
      iconSize: string;
      backgroundColor: string;
      marginRight: string;
      checked: BorderProps & {
        backgroundColor: string;
        iconColor: string;
      };
      disabled: BorderProps & {
        backgroundColor: string;
        iconColor: string;
      };
    };
  dropdown: BorderProps &
    PaddingProps & {
      backgroundColor: string;
      boxShadow: [string, string][];
    };
} & CustomTheme;

type Variant = {
  custom?: CSSInterpolation;
};

type ButtonSizeProps<T> = T & {
  [key in ButtonSizes]: Partial<T>;
};

type InputSizeProps<T> = T & {
  [key in InputSizes]: Partial<T>;
};

type PaddingProps = {
  paddingY?: string;
  paddingX?: string;
  paddingTop?: string;
  paddingBottom?: string;
  paddingLeft?: string;
  paddingRight?: string;
};

type BorderProps = {
  borderRadius?: string;
  borderWidth?: string;
  borderColor?: string;
  borderStyle?: string;
};

type FontProps = {
  fontWeight?: string;
  fontSize?: string;
  lineHeight?: string;
};

type Height = {
  height?: string;
};

type Width = {
  width?: string;
};
