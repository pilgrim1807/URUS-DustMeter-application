import React, { useCallback, useEffect, useState } from 'react';
import { useDebouncedCallback } from 'use-debounce';

export type LoadFunction<T> = (c: { offset: number }) => [T[], number] | Promise<[T[], number]>;

type InfinitePaginationState<T> = {
  status: 'idle' | 'pending' | 'done';
  count: number;
  data: T[];
};

export function useInfinitePagination<T>(
  load: LoadFunction<T>,
  deps: React.DependencyList = []
): [T[], () => void, () => void, boolean, boolean] {
  const [state, setState] = useState<InfinitePaginationState<T>>({
    status: 'idle',
    count: 0,
    data: [],
  });

  const loadMore = useCallback(() => {
    if (state.status == 'done' || state.status == 'pending') {
      return;
    }

    setState({ status: 'pending', count: state.count, data: [...state.data] });
    Promise.resolve(load({ offset: state.count })).then(([items, totalItems]) => {
      const newData = [...state.data, ...items];
      if (newData.length > state.count) {
        setState({ status: newData.length >= totalItems ? 'done' : 'idle', count: newData.length, data: newData });
      }
    });
  }, [state, ...deps]);

  const loadMoreDebounce = useDebouncedCallback(loadMore, 500);

  const next = useCallback(() => {
    loadMoreDebounce();
  }, [state]);

  const reload = useCallback(async () => {
    setState({ status: 'idle', count: 0, data: [] });
    loadMoreDebounce.cancel();
    await loadMoreDebounce();
  }, [state]);

  useEffect(() => {
    reload();
  }, []);

  return [state.data, next, reload, state.status == 'done', state.status == 'pending'];
}
