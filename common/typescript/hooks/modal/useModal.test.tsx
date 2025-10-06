import React from 'react';
import { render, fireEvent, RenderOptions, act } from '@testing-library/react';

import { ModalProvider } from './ModalProvider';
import { generateModalKey, useModal } from './useModal';

const setup = (el: React.ReactElement, options?: Omit<RenderOptions, 'queries'>) => {
    const result = render(<ModalProvider>{el}</ModalProvider>, options);

    return {
      ...result,
      rerender: (ui: React.ReactElement) => setup(ui, { container: result.container })
    };
};

describe('useModal: helpers', () => {
    it('generate unique modal key', () => {
        for (let i = 1; i < 100; i++) {
            expect(generateModalKey()).toEqual(String(i));
        }
    });
});

describe('useModal: positive case', () => {
    const App = () => {
        const [showModal, hideModal] = useModal(() => (
            <div>
                <p>Modal content</p>
                <button onClick={hideModal}>Hide modal</button>
            </div>
        ));
        return <button onClick={showModal}>Show modal</button>;
    };

    it('show modal', () => {
        const screen = setup(<App />);

        act(() => {
            fireEvent.click(screen.getByText('Show modal'));
        });

        expect(screen.queryByText('Modal content')).toBeInTheDocument();
    });

    it('hide modal', () => {
        const screen = setup(<App />);

        act(() => {
            fireEvent.click(screen.getByText('Show modal'));
        });

        act(() => {
            fireEvent.click(screen.getByText('Hide modal'));
        });

        expect(screen.queryByText('Modal content')).not.toBeInTheDocument();
    });

    it('hide modal when parent component unmounts', () => {
        const screen = setup(
            <div>
                <App />
            </div>
        );

        act(() => {
            fireEvent.click(screen.getByText('Show modal'));
        });

        screen.rerender(<div />);

        expect(screen.queryByText('Modal content')).not.toBeInTheDocument();
    });
});

describe('useModal: positive case, multiple modals', () => {
    it('should show multiple modals at the same time', () => {
        const App = () => {
            const [showFirstModal] = useModal(() => <div>First modal content</div>);
            const [showSecondModal] = useModal(() => <div>Second modal content</div>);

            return (
                <div>
                    <button onClick={showFirstModal}>Show first modal</button>
                    <button onClick={showSecondModal}>Show second modal</button>
                </div>
            );
        };

        const screen = setup(<App />);

        act(() => {
            fireEvent.click(screen.getByText('Show first modal'));
            fireEvent.click(screen.getByText('Show second modal'));
        });

        expect(screen.queryByText('First modal content')).toBeInTheDocument();
        expect(screen.queryByText('Second modal content')).toBeInTheDocument();
    });
});

describe('useModal: negative case, calling useModal without ModalProvider', () => {
    const App = () => {
        useModal(() => <div>Modal content</div>);

        return null;
    };

    it('should throw an error', () => {
        const consoleError = jest.fn()
        jest.spyOn(console, 'error').mockImplementation(consoleError);

        expect(
            () => render(<App />)
        ).toThrow(
            new Error('Attempted to call useModal outside of modal context')
        );

        expect(consoleError).toHaveBeenCalled();
    });
});
