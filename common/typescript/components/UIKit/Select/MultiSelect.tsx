import React, { useCallback, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { SelectDrawer } from './Drawer';
import { MultiSelectProps, OptionableSelectOption, SelectOption } from './interfaces';

export const MultiSelect = <T,>(props: React.PropsWithChildren<MultiSelectProps<T>>) => {
  const { selected, options, title, children, onChange, onSearch, onLastElement, ...restProps } = props;

  const [Translate] = useTranslation();

  const onChangeCb = useCallback(
    (option: OptionableSelectOption<T>) => {
      const index = selected.findIndex((v) => v.value === option.value);
      if (index === -1 && option.value) {
        onChange([...selected, option as SelectOption<T>]);
      } else {
        onChange(selected.filter((sv) => sv.value !== option.value));
      }
    },
    [selected]
  );

  const selectedLabel = useMemo(() => {
    if (selected.length > 0) {
      return Translate(props.locale ?? 'uikit.select.selectedCount', { count: selected.length });
    }
    return '';
  }, [selected, props.locale]);

  return (
    <SelectDrawer
      type="multi"
      selectedLabel={selectedLabel}
      selected={selected}
      options={options}
      onChange={onChangeCb}
      onSearch={onSearch}
      onLastElement={onLastElement}
      title={title}
      {...restProps}
    >
      {props.children}
    </SelectDrawer>
  );
};
