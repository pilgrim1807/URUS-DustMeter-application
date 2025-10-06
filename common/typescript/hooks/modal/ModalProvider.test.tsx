import React from 'react';
import {
  cleanup,
  render,
  fireEvent,
  act,
} from '@testing-library/react';
import { ModalProvider, useModal } from './index';

describe('ModalProvider: custom container', () => {
    afterEach(() => {
        cleanup();
    });

    const RootComponent: React.FC<{children?: React.ReactNode}> = ({ children }) => (
        <div data-testid="custom-root">{children}</div>
    );

    const App = () => {
        const [showModal] = useModal(() => <div>Modal content</div>);

        return <button onClick={showModal}>Show modal</button>;
    };

    it('render modals inside custom root component', () => {
        const screen = render(
            <ModalProvider rootComponent={RootComponent}>
                <App />
            </ModalProvider>
        );

        act(() => {
            fireEvent.click(screen.getByText('Show modal'));
        });

        expect(screen.getByTestId('custom-root')).toContainElement(
            screen.getByText('Modal content')
        );
    });

    it('render modals inside the specified root element', () => {
        const customRoot = document.createElement('div');
        document.body.appendChild(customRoot);

        const screen = render(
            <ModalProvider container={customRoot}>
                <App />
            </ModalProvider>
        );

        act(() => {
            fireEvent.click(screen.getByText('Show modal'));
        });

        expect(customRoot).toContainElement(screen.getByText('Modal content'));
    });
});
