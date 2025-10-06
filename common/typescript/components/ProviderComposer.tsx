import React from 'react';

type ComposerProps = {
  providers: Array<[(...args: any[]) => any, any] | [(...args: any[]) => any]>;
  children?: React.ReactNode;
};

export const provider = <F extends (...args: any[]) => any>(
  provider: F,
  props: Omit<Parameters<F>[0], 'children'> = {} as Omit<Parameters<F>[0], 'children'>
): [F, Omit<Parameters<F>[0], 'children'>] => [provider, props];

export const Composer = ({ providers, children }: ComposerProps) => {
  for (let i = providers.length - 1; i >= 0; --i) {
    const [Provider, props] = providers[i];
    children = <Provider {...props}>{children}</Provider>;
  }
  return <React.Fragment>{children}</React.Fragment>;
};
