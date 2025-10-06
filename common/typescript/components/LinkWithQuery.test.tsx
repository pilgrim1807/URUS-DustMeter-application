import React from 'react';
import { render, screen } from '@testing-library/react';
import { Route, Router, Routes } from 'react-router-dom';
import { createMemoryHistory } from 'history';
import LinkWithQuery from './LinkWithQuery';
import userEvent from '@testing-library/user-event';

describe('Link with query components', () => {
  it('render with props & children', async () => {
    const historyMock = createMemoryHistory();
    const clickFn = jest.fn();

    render(<Router location={'/?test1=12345&test2=23456'} navigator={historyMock}>
        <Routes>
          <Route path={'/'} element={
            <LinkWithQuery onClick={clickFn} to={'/testpath'}>
              test
            </LinkWithQuery>
            } />
        </Routes>
      </Router>
    );

    const link = await screen.findByRole('link') as HTMLLinkElement;
    expect(link).toEqualTextContent('test');
    expect(link.href).toBe('/testpath?test1=12345&test2=23456');

    await userEvent.click(link);
    expect(clickFn).toBeCalledTimes(1);
  });
});
