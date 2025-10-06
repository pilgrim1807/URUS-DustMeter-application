import { useCallback, useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { None, Option } from 'oxide.ts';
import { isEmpty } from '@common/typescript/helpers/isEmpty';

type AvailableParamTypes = string | boolean | number | Date;

export type TypedSearchParams = {
  [key in string]: (v: string) => Option<AvailableParamTypes | Array<AvailableParamTypes>>;
};
export type TypedSearchParamsResult<T extends TypedSearchParams> = {
  [key in keyof T]: ReturnType<T[key]>;
};
export type TypedSearchParamsResultUnwrap<T extends TypedSearchParams> = {
  [key in keyof T]: ReturnType<T[key]> extends Option<infer V> ? V : never;
};
export type TypedSearchParamsMap<T> = {
  [key in keyof T]: string;
};

export const ARRAY_QUERY_SEPARATOR = ',';

export const useTypedSearchParams = <T extends TypedSearchParams>(
  mappers: T
): [TypedSearchParamsResult<T>, (params: Partial<TypedSearchParamsResultUnwrap<T>>) => void] => {
  const [searchParams, setSearchParams] = useSearchParams();
  const [mappedTypedSearchParams, setMappedTypedSearchParams] = useState<TypedSearchParamsResult<T>>(
    Object.keys(mappers).reduce((acc, key) => {
      acc[key as keyof TypedSearchParamsResult<T>] = None as ReturnType<T[keyof T]>;
      return acc;
    }, {} as TypedSearchParamsResult<T>)
  );

  const getTypedSearchParams = (searchParams: URLSearchParams): TypedSearchParamsMap<T> => {
    const map: Record<string, string> = {};
    for (const [key, value] of searchParams) {
      map[key] = value;
    }
    return map as TypedSearchParamsMap<T>;
  };

  const mapValueToString = (v: AvailableParamTypes | AvailableParamTypes[]): string => {
    if (typeof v === 'string') {
      return v;
    }
    if (v instanceof Date) {
      return v.getTime().toString();
    }
    if (Array.isArray(v)) {
      return v.map(mapValueToString).join(ARRAY_QUERY_SEPARATOR);
    }
    return String(v);
  };

  const onUpdateQuery = useCallback(
    (params: Partial<TypedSearchParamsResultUnwrap<T>>) => {
      const newSearchParams = new URLSearchParams(searchParams);
      for (const key in params) {
        newSearchParams.delete(key);

        const value = params[key];
        if (!isEmpty(value)) {
          const newParamValue = mapValueToString(value as AvailableParamTypes);
          newSearchParams.append(key, newParamValue);
        }
      }
      setSearchParams(newSearchParams);
    },
    [searchParams, setSearchParams, mapValueToString]
  );

  useEffect(() => {
    const typedSearchParams = getTypedSearchParams(searchParams);
    const mapped: TypedSearchParamsResult<T> = {} as TypedSearchParamsResult<T>;
    for (const key in mappers) {
      mapped[key] = mappers[key](typedSearchParams[key]) as TypedSearchParamsResult<T>[keyof T];
    }
    setMappedTypedSearchParams(mapped);
  }, [searchParams]);

  return [mappedTypedSearchParams, onUpdateQuery];
};
