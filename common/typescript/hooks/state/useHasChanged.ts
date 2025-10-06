import { usePrevious } from './usePrevious';

export const useHasChanged = <T>(val: T) => {
  const prevVal = usePrevious<T>(val);
  return prevVal !== val;
};
