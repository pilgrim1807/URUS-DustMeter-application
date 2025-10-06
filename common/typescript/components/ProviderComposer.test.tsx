import React from 'react';
import { Composer, provider } from './ProviderComposer';
import { screen, render } from '@testing-library/react';

describe('ProviderComposer', () => {
  it('should compose providers', async () => {
    const Provider1: React.FC<{ prop: string, children?: React.ReactNode }> = ({ prop, children }) => {
      return <>
        <div data-testid="provider1Prop">{prop}</div>
        {children}
      </>;
    };

    const Provider2: React.FC<{ prop: number, children?: React.ReactNode }> = ({ prop, children }) => {
      return <>
        <div data-testid="provider2Prop">{prop}</div>
        {children}
      </>;
    };

    const Component: React.FC = () => {
      return <Composer providers={[provider(Provider1, { prop: 'test' }), provider(Provider2, { prop: 1 })]}>
        <div data-testid="children" />
      </Composer>;
    };


    render(<Component />);
    expect(screen.getByTestId('provider1Prop')).toEqualTextContent('test');
    expect(screen.getByTestId('provider2Prop')).toEqualTextContent('1');
    expect(screen.getByTestId('children')).toBeInTheDocument();
  });
});
