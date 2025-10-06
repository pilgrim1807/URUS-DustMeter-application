import React from 'react';
import { WhenDefined } from './WhenDefined';
import { render, screen } from '@testing-library/react';

describe('WhenDefined', () => {
  it('should not rendered children when properties is null or undefined', async () => {
    const Component: React.FC = () => {
      return <WhenDefined properties={{ a: undefined, b: null, c: 10 }} render={({ a, b, c }) => <>
        <div data-testid="a">{a}</div>
        <div data-testid="b">{b}</div>
        <div data-testid="c">{c}</div>
      </>} />;
    };

    render(<Component />);
    expect(screen.queryByTestId('a')).toBeNull();
    expect(screen.queryByTestId('b')).toBeNull();
    expect(screen.queryByTestId('c')).toBeNull();
  });

  it('should rendered children when properties is not null or undefined', async () => {
    const Component: React.FC = () => {
      return <WhenDefined properties={{ a: 1, b: 'asd', c: [] }} render={({ a, b, c }) => <>
        <div data-testid="a">{a}</div>
        <div data-testid="b">{b}</div>
        <div data-testid="c">{c.length}</div>
      </>} />;
    };

    render(<Component />);
    expect(screen.getByTestId('a')).toEqualTextContent('1');
    expect(screen.queryByTestId('b')).toEqualTextContent('asd');
    expect(screen.queryByTestId('c')).toEqualTextContent('0');
  });
});
