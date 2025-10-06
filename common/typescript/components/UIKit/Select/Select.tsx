import React, { useCallback, useMemo } from 'react';
import { SelectDrawer } from './Drawer';
import { SelectOption, SingleSelectProps } from './interfaces';

export const Select = <T,>(props: React.PropsWithChildren<SingleSelectProps<T>>) => {
  const { selected, options, title, emptyOption, children, onChange, onSearch, onLastElement, ...restProps } = props;

  const selectedLabel = useMemo(() => {
    if (selected && typeof selected.value !== 'undefined') {
      return selected.label;
    }
    return '';
  }, [selected]);

  const getOptions = useMemo(() => {
    if (typeof emptyOption !== 'undefined') {
      return [
        {
          label: emptyOption,
          value: undefined,
        } as SelectOption<T>,
        ...options,
      ];
    }
    return options;
  }, [emptyOption, options]);

  return (
    <SelectDrawer
      type="single"
      selectedLabel={selectedLabel}
      selected={selected ? [selected] : []}
      options={getOptions}
      onChange={onChange}
      onSearch={onSearch}
      onLastElement={onLastElement}
      title={title}
      {...restProps}
    >
      {props.children}
    </SelectDrawer>
  );
};
