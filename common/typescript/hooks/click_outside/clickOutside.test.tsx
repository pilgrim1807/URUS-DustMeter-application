import React, { createRef } from 'react';
import { act, render } from '@testing-library/react';
import { useClickOutside } from './clickOutside';

describe('click outside hook', () => {
    const eventsMap: Record<string, EventListener> = {};
    document.addEventListener = jest.fn((event, cb) => {
        eventsMap[event] = cb as EventListener;
    });

    const TestScreen: React.FC<{
        onClickOutside: () => void;
    }> = ({ onClickOutside }) => {
        const ref = createRef<HTMLDivElement>();
        useClickOutside(ref, onClickOutside);

        return <div>
            <div data-testid="wrapper">
                <div data-testid="element" ref={ref}>
                    <button data-testid="button">Click me</button>
                </div>
            </div>
        </div>
    };

    function setup(onClickOutside: () => void) {
        const screen = render(
            <TestScreen onClickOutside={onClickOutside} />
        );
        return {screen};
    }

    it('fire callback on click outside of element', () => {
        const clickedOutside = jest.fn();
        const {screen} = setup(clickedOutside);

        const wrapper = screen.getByTestId('wrapper');
        act(() => {
            eventsMap.mousedown({
                ...new MouseEvent('click', {
                    bubbles: true,
                }),
                target: wrapper,
            });
        });

        expect(clickedOutside).toBeCalledTimes(1);
    });

    it('do not fire callback on click on element', () => {
        const clickedOutside = jest.fn();
        const {screen} = setup(clickedOutside);

        const element = screen.getByTestId('element');
        act(() => {
            eventsMap.mousedown({
                ...new MouseEvent('click', {
                    bubbles: true,
                }),
                target: element,
            });
        });

        expect(clickedOutside).toBeCalledTimes(0);
    });

    it('do not fire callback on click on children', () => {
        const clickedOutside = jest.fn();
        const {screen} = setup(clickedOutside);

        const button = screen.getByTestId('button');
        act(() => {
            eventsMap.mousedown({
                ...new MouseEvent('click', {
                    bubbles: true,
                }),
                target: button,
            });
        });

        expect(clickedOutside).toBeCalledTimes(0);
    });
});
