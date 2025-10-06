import { render, screen } from '@testing-library/react';
import React from 'react';
import userEvent from '@testing-library/user-event';
import { DOTS, Pagination } from './Pagination';

describe('Pagination test', () => {
  const classNames = {
    paginationList: 'list',
    paginationItem: 'paginationItem',
    paginationItemDots: 'paginationItemDots',
    paginationItemSelected: 'paginationItemSelected',
    paginationItemDisabled: 'paginationItemDisabled',
  };
  it('Total amount < items per page', async () => {
    render(
      <Pagination
        classNames={classNames}
        pageNeighbours={1}
        currentPage={1}
        onSelectPage={jest.fn()}
        itemsPerPage={20}
        totalAmount={19}
      />
    );

    expect(screen.queryByRole('list')).toBeNull();
    expect(screen.queryAllByRole('listitem')).toEqual([]);
  });

  it('Test 2 pages, 2nd page should be active, to forward should has disabled class, click not mutated state', async () => {
    const onSelectPage = jest.fn();
    render(
      <Pagination
        classNames={classNames}
        pageNeighbours={1}
        onSelectPage={onSelectPage}
        currentPage={1}
        itemsPerPage={10}
        totalAmount={20}
      />
    );

    expect(await screen.findByRole('list')).toBeInTheDocument();
    const paginationItems = await screen.findAllByRole('listitem');
    expect(paginationItems.map((item) => item.textContent)).toEqual(['«', '1', '2', '»']);

    expect(paginationItems[0]).toHaveClass('paginationItemDisabled');
    expect(paginationItems[1]).toHaveClass('paginationItemSelected');
    expect(paginationItems[2]).not.toHaveClass('paginationItemSelected');
    expect(paginationItems[3]).not.toHaveClass('paginationItemDisabled');

    await userEvent.click(paginationItems[0]);
    expect(onSelectPage).not.toHaveBeenCalled();

    await userEvent.click(paginationItems[3]);
    expect(onSelectPage).toHaveBeenCalledWith(2);
  });

  it('Test 2 pages, 1st page should be active, to back should has disabled class, click not mutated state', async () => {
    const onSelectPage = jest.fn();
    render(
      <Pagination
        classNames={classNames}
        pageNeighbours={1}
        onSelectPage={onSelectPage}
        currentPage={2}
        itemsPerPage={10}
        totalAmount={20}
      />
    );

    expect(await screen.findByRole('list')).toBeInTheDocument();
    const paginationItems = await screen.findAllByRole('listitem');
    expect(paginationItems.map((item) => item.textContent)).toEqual(['«', '1', '2', '»']);

    expect(paginationItems[0]).not.toHaveClass('paginationItemDisabled');
    expect(paginationItems[1]).not.toHaveClass('paginationItemSelected');
    expect(paginationItems[2]).toHaveClass('paginationItemSelected');
    expect(paginationItems[3]).toHaveClass('paginationItemDisabled');

    await userEvent.click(paginationItems[0]);
    expect(onSelectPage).toHaveBeenCalledWith(1);

    await userEvent.click(paginationItems[3]);
    expect(onSelectPage).toHaveBeenCalledTimes(1);
  });

  it('Click on current page not called onSelectPage fn', async () => {
    const onSelectPage = jest.fn();
    render(
      <Pagination
        classNames={classNames}
        pageNeighbours={1}
        onSelectPage={onSelectPage}
        currentPage={1}
        itemsPerPage={10}
        totalAmount={20}
      />
    );

    const paginationItems = await screen.findAllByRole('listitem');

    await userEvent.click(paginationItems[1]);
    expect(onSelectPage).not.toHaveBeenCalled();
  });

  it('Test a large numbers of pages, active page in middle, first & last page should be rendered', async () => {
    render(
      <Pagination
        classNames={classNames}
        pageNeighbours={1}
        currentPage={10}
        onSelectPage={jest.fn()}
        itemsPerPage={10}
        totalAmount={200}
      />
    );

    expect(screen.getAllByRole('listitem').map((item) => item.textContent)).toEqual([
      '«',
      '1',
      DOTS,
      '9',
      '10',
      '11',
      DOTS,
      '20',
      '»',
    ]);
  });

  it('Test onSelectPage fn prop', async () => {
    const onSelectPage = jest.fn();

    render(
      <Pagination
        classNames={classNames}
        pageNeighbours={1}
        currentPage={10}
        onSelectPage={onSelectPage}
        itemsPerPage={10}
        totalAmount={200}
      />
    );

    const paginationItems = await screen.findAllByRole('listitem');
    await userEvent.click(paginationItems[paginationItems.length - 2]);

    expect(onSelectPage).toBeCalledWith(20);
  });
});
