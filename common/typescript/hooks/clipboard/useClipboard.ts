import copy from 'copy-to-clipboard';
import { useCallback } from 'react';

interface Options {
  onSuccess?: () => any,
  onError?: () => any,
}

export const useClipboard = (options?: Options) => {
  return useCallback((text: string) => {
    const copied = copy(text);
    if (copied) {
      options?.onSuccess && options.onSuccess();
      return;
    }
    options?.onError && options.onError();
  }, [options]);
};

export default useClipboard;
