import userEvent from '@testing-library/user-event';
import flushPromises from 'flush-promises';
import React from 'react';
import { Route, Routes, MemoryRouter } from 'react-router-dom';
import { render, screen } from '@testing-library/react';
import { useTypedSearchParams, ARRAY_QUERY_SEPARATOR } from './useTypedSearchParams';
import { maybeString, maybeArray, maybeBoolean, maybeFloat, maybeInt } from '@common/typescript/helpers/functionsMaybe';

describe('useTypedSearchParams hook', () => {
  const Component: React.FC = () => {
    const [searchParams, setSearchParams] = useTypedSearchParams({
      search: maybeString,
      page: maybeInt,
      params: (v) => maybeArray(v, maybeInt, ARRAY_QUERY_SEPARATOR),
      flag: maybeBoolean,
      coor: maybeFloat,
    });

    return <>
      <div data-testid='search'>{searchParams.search.unwrapOr('notFoundSearch')}</div>
      <div data-testid='page'>{searchParams.page.unwrapOr(1)}</div>
      <div data-testid='params'>{searchParams.params.unwrapOr([]).join(',')}</div>
      <div data-testid='flag'>{searchParams.flag.unwrapOr(false) ? 'true' : 'false'}</div>
      <div data-testid='coor'>{searchParams.coor.unwrapOr(0.1)}</div>

      <button data-testid='setSearch' onClick={() => setSearchParams({ search: 'setSearchTest' })} />
      <button data-testid='setPage' onClick={() => setSearchParams({ page: 10 })} />
      <button data-testid='setParams' onClick={() => setSearchParams({ params: [4, 5, 6] })} />
      <button data-testid='setFlag' onClick={() => setSearchParams({ flag: true })} />
      <button data-testid='setCoor' onClick={() => setSearchParams({ coor: 2.1 })} />
    </>;
  };

  it('should correct uwrap get params from query', async () => {
    const search = 'search';
    const page = 2;
    const params = [1, 2, 3];
    const flag = true;
    const coor = 1.1;
    const initialPoint = `/?search=${search}&page=${page}&params=${params.join(ARRAY_QUERY_SEPARATOR)}&flag=${flag}&coor=${coor}`;
    render(<MemoryRouter initialEntries={[initialPoint]}>
      <Routes>
        <Route path='/' element={<Component />} />
      </Routes>
    </MemoryRouter>);

    await flushPromises();

    expect(await screen.findByTestId('search')).toEqualTextContent(search);
    expect(await screen.findByTestId('page')).toEqualTextContent(page.toString());
    expect(await screen.findByTestId('params')).toEqualTextContent(params.join(','));
    expect(await screen.findByTestId('flag')).toEqualTextContent('true');
    expect(await screen.findByTestId('coor')).toEqualTextContent(coor.toString());
  });

  it('should correct uwrapOr if query not found', async () => {
    render(<MemoryRouter initialEntries={['/']}>
      <Routes>
        <Route path='/' element={<Component />} />
      </Routes>
    </MemoryRouter>);

    await flushPromises();

    expect(await screen.findByTestId('search')).toEqualTextContent('notFoundSearch');
    expect(await screen.findByTestId('page')).toEqualTextContent('1');
    expect(await screen.findByTestId('params')).toEqualTextContent('');
    expect(await screen.findByTestId('flag')).toEqualTextContent('false');
    expect(await screen.findByTestId('coor')).toEqualTextContent('0.1');
  });

  it('should correct wrap get params to query', async () => {
    render(<MemoryRouter initialEntries={['/']}>
      <Routes>
        <Route path='/' element={<Component />} />
      </Routes>
    </MemoryRouter>);

    await flushPromises();

    await userEvent.click(screen.getByTestId('setSearch'));
    await userEvent.click(screen.getByTestId('setPage'));
    await userEvent.click(screen.getByTestId('setParams'));
    await userEvent.click(screen.getByTestId('setFlag'));
    await userEvent.click(screen.getByTestId('setCoor'));
    await flushPromises();

    expect(await screen.findByTestId('search')).toEqualTextContent('setSearchTest');
    expect(await screen.findByTestId('page')).toEqualTextContent('10');
    expect(await screen.findByTestId('params')).toEqualTextContent('4,5,6');
    expect(await screen.findByTestId('flag')).toEqualTextContent('true');
    expect(await screen.findByTestId('coor')).toEqualTextContent('2.1');
  });
});
