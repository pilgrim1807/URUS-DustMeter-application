import React, { useCallback, useEffect, useRef, useState } from 'react';

export type SelectOption<T> = {
  value: T;
  label: string;
};

export type SelectMapper<T, V> = (v: T) => SelectOption<V>;

export type UseSelectConfig<T, V, Mapper = SelectMapper<T, V>> = {
  mapper?: Mapper;
};

/**
 * A hook to map options to SelectOptions
 * @param options - the options that you want to map
 * @param config - the configuration to map the options
 * @param deps - the dependencies to update the mapped options
 * @returns a tuple with the mapped options and a function to set the options
 */
export const useSelectOptions = <T, V>(options: T[], config?: UseSelectConfig<T, V>, deps?: React.DependencyList) => {
  const mapOptions = (options: T[]) =>
    options.map((v) => {
      return config && config.mapper ? config.mapper(v) : (v as SelectOption<V>);
    });

  const optionsRef = useRef<T[]>();
  const [innerOptions, setInnerOptions] = useState<SelectOption<V>[]>(mapOptions(options));

  useEffect(() => {
    if (optionsRef.current !== options) {
      setInnerOptions(mapOptions(options));
      optionsRef.current = options;
    }
  }, deps);

  const setOptions = useCallback((newOptions: T[]) => {
    setInnerOptions(mapOptions(newOptions));
  }, []);

  return [innerOptions, setOptions] as const;
};

/**
 * A hook to store the selected value
 * @param value - the value to get the selected value from
 * @param deps - the dependencies to update the selected value
 * @returns a tuple with the selected value and a function to set the selected value
 */
export const useSelectedValue = <V>(
  value?: SelectOption<V>,
  deps?: React.DependencyList
): [SelectOption<V> | undefined, React.Dispatch<React.SetStateAction<SelectOption<V> | undefined>>] => {
  const [selectValue, setSelectValue] = useState<SelectOption<V> | undefined>(value);
  return [selectValue, setSelectValue];
};
