import React, { useState } from 'react';
import { cleanup, fireEvent, render, act } from '@testing-library/react';
import useClipboard from './useClipboard';

jest.mock('copy-to-clipboard', () => {
    return jest.fn().mockImplementation((text: string) => {
        return text !== 'Fail';
    });
});

describe('useClipboard hook', () => {
    afterEach(() => {
        cleanup();
    });

    it('display success message', () => {
        const Component = () => {
            const [result, setResult] = useState<boolean>();
            const copy = useClipboard({
                onSuccess: () => setResult(true),
                onError: () => setResult(false),
            });

            return <button onClick={() => copy('Text to copy')} data-testid="button">
                {result === undefined && 'Initial state'}
                {result === false && 'Fail'}
                {result === true && 'Success'}
            </button>
        };

        const screen = render(<Component />);
        const button = screen.getByTestId('button');

        expect(button).toEqualTextContent('Initial state');

        act(() => {
            fireEvent.click(button);
        });

        expect(button).toEqualTextContent('Success');
    });

    it('negative case: display error', () => {
        const Component = () => {
            const [result, setResult] = useState<boolean>();
            const copy = useClipboard({
                onSuccess: () => setResult(true),
                onError: () => setResult(false)
            });

            return <div>
                <button onClick={() => copy('Fail')} data-testid="button">
                    {result === undefined && 'Initial state'}
                    {result === false && 'Fail'}
                    {result === true && 'Success'}
                </button>
            </div>;
        };

        const screen = render(<Component />);
        const button = screen.getByTestId('button');

        expect(button).toEqualTextContent('Initial state');

        act(() => {
            fireEvent.click(button);
        });

        expect(button).toEqualTextContent('Fail');
    });
});
