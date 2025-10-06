import { useEffect, useState } from 'react';
import { Option } from 'oxide.ts';

export type OptinableObject<N> = {
  [key: string]: Option<any> | Array<Option<any>> | Array<OptinableObject<N>> | OptinableObject<N>;
};
type OptionableInner<N> = Option<any> | Array<Option<any>> | Array<OptinableObject<N>> | OptinableObject<N>;

export type UnwrapNested<T> = T extends Option<infer U>
  ? UnwrapNested<U>
  : T extends Array<Option<infer U>>
  ? Array<UnwrapNested<U>>
  : T extends object
  ? { [K in keyof T]: UnwrapNested<T[K]> }
  : any;

export const unwrapOrDefaults = <N, T extends OptionableInner<N>, D extends UnwrapNested<T>>(inner: T, defaults: D): D => {
  if (Option.is(inner)) {
    return inner.unwrapOr(defaults) as D;
  }

  if (Array.isArray(inner)) {
    return inner.map((i, key) => unwrapOrDefaults(i, defaults[key])) as D;
  }

  if (inner instanceof Date) {
    return inner as any;
  }

  if (typeof inner === 'object') {
    const result: D = {} as D;

    for (const key in inner) {
      const value = (inner as OptinableObject<N>)[key];
      result[key] = unwrapOrDefaults(value, defaults[key]);
    }

    return result;
  }

  return defaults;
};

export const useUnwrapOrDefaults = <N, T extends OptionableInner<N>, D extends UnwrapNested<T>>(inner: T, defaults: D): D => {
  const [unwrapped, setUnwrapped] = useState<D>(defaults);

  useEffect(() => {
    setUnwrapped(unwrapOrDefaults(inner, defaults));
  }, [inner]);

  return unwrapped;
};
