export type SelectGroup = { type: 'group'; label: string };
export type SelectOption<T> = { label: string; value: T };
export type OptionableSelectOption<T> = SelectOption<T | undefined>;

interface InputConfiguration {
  success?: boolean;
  error?: unknown;
  floating?: boolean;
  block?: boolean;
}

export interface SelectProps extends InputConfiguration {
  title: string;
  searchPlaceholder?: string;
  onSearch?: (value: string) => void;
  onLastElement?: () => void;
}

export interface SingleSelectStrict<T> extends SelectProps {
  emptyOption?: undefined;
  selected?: SelectOption<T>;
  options: Array<SelectOption<T>>;
  onChange: (selected: SelectOption<T>) => void;
}
export interface SingleSelectPropsWithEmpty<T> extends SelectProps {
  emptyOption: string;
  selected?: SelectOption<T>;
  options: Array<SelectOption<T>>;
  onChange: (selected: SelectOption<T | undefined>) => void;
}

export type SingleSelectProps<T> = SingleSelectStrict<T> | SingleSelectPropsWithEmpty<T>;

export interface MultiSelectProps<T> extends SelectProps {
  selected: Array<SelectOption<T>>;
  options: Array<SelectOption<T>>;
  locale?: string;
  onChange: (selectedValues: Array<SelectOption<T>>) => void;
}

export interface SelectLocale {
  uikit: {
    select: {
      selectedCount_one: string;
      selectedCount_few: string;
      selectedCount_many: string;
      selectedCount_other: string;
    };
  };
}
