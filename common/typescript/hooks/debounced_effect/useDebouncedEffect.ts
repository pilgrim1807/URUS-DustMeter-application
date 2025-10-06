import React, { useEffect, useRef } from 'react';

export const useDebouncedEffect = (callback: () => void, deps: React.DependencyList, timeout: number = 50) => {
  const ref = useRef<number>();

  useEffect(() => {
    clearTimeout(ref.current);
    ref.current = window.setTimeout(callback, timeout);
    return () => clearTimeout(ref.current);
  }, deps);
};
