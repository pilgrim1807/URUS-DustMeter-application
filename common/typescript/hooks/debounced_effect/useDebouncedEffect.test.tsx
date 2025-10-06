import React, { useState } from 'react';
import { render } from '@testing-library/react';
import { useDebouncedEffect } from './useDebouncedEffect';

describe('useDebouncedEffect hook', () => {
  it('should only last callback to be called after debounce timeout', async () => {
    jest.useFakeTimers();
    const Component: React.FC<{cb: () => void}> = ({ cb }) => {
      const [state1] = useState<boolean>();
      const [state2] = useState<boolean>();
      const [state3] = useState<boolean>();
      const [state4] = useState<boolean>();

      useDebouncedEffect(() => {
        cb();
      }, [state1, state2, state3, state4], 2000);

      return <></>;
    };

    const cb = jest.fn();
    render(<Component cb={cb} />);

    expect(cb).not.toHaveBeenCalled();
    jest.advanceTimersByTime(2100);
    expect(cb).toHaveBeenCalledTimes(1);
  });
});
