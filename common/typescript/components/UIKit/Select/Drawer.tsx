import React, { useCallback, useMemo, useState } from 'react';
import { css } from '@emotion/react';
import { Box, FontWeight, Icon, Margin, SpacingT } from '@common/typescript/components/Fragments';
import { LastElementObserver } from '@common/typescript/components/LastElementObserver';
import { Checkbox, Dropdown, FormElement, Input, Label } from '@common/typescript/components/UIKit';
import { OptionableSelectOption, SelectGroup, SelectOption, SelectProps } from './interfaces';

interface SelectDrawerProps<T> extends SelectProps {
  type: 'multi' | 'single';
  selectedLabel?: string;
  searchPlaceholder?: string;
  selected: Array<SelectOption<T>>;
  options: Array<SelectGroup | SelectOption<T>>;
  onChange: (selected: SelectOption<T>) => void;
  onSearch?: (value: string) => void;
  onLastElement?: () => void;
}

interface SelectItemProps<T> {
  type: 'multi' | 'single';
  option: SelectOption<T>;
  selected: boolean;
  innerRef?: React.ForwardedRef<HTMLDivElement>;
  onChange: (option: SelectOption<T>) => void;
}

const SelectDrawerComponent = <T,>({
  type,
  selected,
  options,
  title,
  selectedLabel,
  searchPlaceholder,
  children,
  onChange,
  onSearch,
  onLastElement,
  ...restProps
}: React.PropsWithChildren<SelectDrawerProps<T>>) => {
  const [isSelectVisible, setIsSelectVisible] = useState<boolean>(false);
  const [search, setSearch] = useState<string>('');

  const isOptionSelected = useCallback(
    (option: OptionableSelectOption<T>): boolean => {
      return selected.findIndex((sv) => sv.value === option.value) !== -1;
    },
    [selected]
  );

  const isSelectedMap = useMemo(() => {
    const selectedMap = new Map();

    options.forEach((option) => {
      if ('value' in option) {
        selectedMap.set(option, isOptionSelected(option));
      }
    });

    return selectedMap;
  }, [options, selected]);

  const onSearchUpdate = useCallback(
    (evt: React.ChangeEvent<HTMLInputElement>) => {
      setSearch(evt.target.value);
      onSearch && onSearch(evt.target.value);
    },
    [onSearch]
  );

  const selectSearchInput = useMemo(() => {
    if (!onSearch) {
      return null;
    }
    return (
      <Margin b={4}>
        <FormElement floating={false} block={true} error={false} success={false}>
          <Input
            placeholder={searchPlaceholder || ''}
            size="sm"
            icon={<Icon.Search />}
            iconPosition="left"
            as="input"
            type="text"
            value={search}
            onChange={onSearchUpdate}
          />
        </FormElement>
      </Margin>
    );
  }, [searchPlaceholder, search, onSearch, onSearchUpdate]);

  const selectIcon = useMemo(() => (isSelectVisible ? <Icon.ChevronUp /> : <Icon.ChevronDown />), [isSelectVisible]);

  const toggleSelectVisible = useCallback(() => setIsSelectVisible((visible) => !visible), [isSelectVisible]);
  const onLastElementCallback = useCallback(() => {
    if (onLastElement) {
      onLastElement();
    }
  }, [onLastElement]);

  return (
    <React.Fragment>
      <Dropdown
        element={
          <Input
            type="text"
            icon={selectIcon}
            iconPosition="right"
            value={selectedLabel || ''}
            placeholder={title}
            readOnly={true}
            onClick={toggleSelectVisible}
            {...restProps}
          >
            {children}
          </Input>
        }
        dropdownVisible={isSelectVisible}
        onDropdownVisible={setIsSelectVisible}
      >
        {selectSearchInput}
        <Box as="div">
          <LastElementObserver onLastElement={onLastElementCallback} observe={!!onLastElement}>
            {options.map((option, i) =>
              'type' in option ? (
                <SelectGroupItem key={i} group={option} />
              ) : (
                <SelectItemRef type={type} key={i} option={option} selected={isSelectedMap.get(option)} onChange={onChange} />
              )
            )}
          </LastElementObserver>
        </Box>
      </Dropdown>
    </React.Fragment>
  );
};

export const SelectDrawer = React.memo(SelectDrawerComponent) as typeof SelectDrawerComponent;

export const SelectGroupItem = ({ group }: { group: SelectGroup }) => {
  return (
    <Box as="div" css={selectGroupItemStyle}>
      {group.label}
    </Box>
  );
};

const selectGroupItemStyle = css([SpacingT(1), FontWeight('500')]);

export const SelectItem = <T,>({ type, option, selected, innerRef, onChange }: SelectItemProps<T>) => {
  const onChangeCallback = useCallback(() => {
    onChange(option);
  }, [onChange, option]);

  return (
    <Box as="div" css={selectItemStyle} ref={innerRef}>
      <Label>
        <Checkbox type={type === 'multi' ? 'checkbox' : 'radio'} onChange={onChangeCallback} checked={selected} />
        {option.label}
      </Label>
    </Box>
  );
};

const SelectItemRef = React.memo(
  React.forwardRef(<T,>(props: SelectItemProps<T>, ref: React.ForwardedRef<HTMLDivElement>) => (
    <SelectItem innerRef={ref} {...props} />
  ))
) as <T>(props: SelectItemProps<T> & { ref?: React.ForwardedRef<HTMLDivElement> }) => JSX.Element;

const selectItemStyle = css([SpacingT(1)]);
