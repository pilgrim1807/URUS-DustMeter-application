import React, { useState } from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useInfinitePagination, LoadFunction } from './useInfinitePagination';

describe('useInfinitePagination hook', () => {
  it('should have correct behavior', async () => {
    const Component: React.FC<{
      loadFn: LoadFunction<number>
    }> = ({ loadFn }) => {
      const [state] = useState<boolean>();
      const [data, next, reload, isDone, isLoading] = useInfinitePagination(loadFn, [state]);

      return <>
        <div data-testid="isLoading">{isLoading ? 'Loading' : 'Loaded'}</div>
        <div data-testid="isDone">{isDone ? 'Done' : 'Not done'}</div>
        <div data-testid="data">{data.map((item) => item.toString()).join(',')}</div>
        <button data-testid="next" onClick={() => next()} />
        <button data-testid="reload" onClick={() => reload()} />
      </>;
    };

    const loadFn: LoadFunction<number> = async ({ offset }) => {
      return [[offset + 1, offset + 2, offset + 3, offset + 4, offset + 5], 10];
    };

    render(<Component loadFn={loadFn} />);

    await waitFor(async () => {
      expect(await screen.findByTestId('isLoading')).toEqualTextContent('Loaded');
      expect(await screen.findByTestId('isDone')).toEqualTextContent('Not done');
      expect(await screen.findByTestId('data')).toEqualTextContent('1,2,3,4,5');
    });


    const nextButton = await screen.findByTestId('next');
    await userEvent.click(nextButton);

    await waitFor(async () => {
      expect(await screen.findByTestId('isLoading')).toEqualTextContent('Loaded');
      expect(await screen.findByTestId('isDone')).toEqualTextContent('Done');
      expect(await screen.findByTestId('data')).toEqualTextContent('1,2,3,4,5,6,7,8,9,10');
    });

    await userEvent.click(screen.getByTestId('reload'));

    await waitFor(async () => {
      expect(await screen.findByTestId('isLoading')).toEqualTextContent('Loaded');
      expect(await screen.findByTestId('data')).toEqualTextContent('1,2,3,4,5');
      expect(await screen.findByTestId('isDone')).toEqualTextContent('Not done');
    });
  });
});
