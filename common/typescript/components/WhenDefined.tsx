import React from 'react';

type ExtractNonNullableProp<T> = {
  [K in keyof T]-?: NonNullable<T[K]>;
};

type Props<T> = {
  properties: T;
  render: (property: ExtractNonNullableProp<T>) => JSX.Element;
};

export const WhenDefined = <T,>({ properties, render }: React.PropsWithChildren<Props<T>>) => {
  for (const key in properties) {
    if (typeof properties[key] === 'undefined' || properties[key] === null) {
      return null;
    }
  }

  return render(properties as ExtractNonNullableProp<T>);
};
