import React, { useEffect, useState } from 'react';

export const DOTS = '...';

export const Pagination: React.FC<{
  totalAmount: number;
  itemsPerPage: number;
  currentPage: number;
  pageNeighbours: number;
  onSelectPage: (page: number) => void;
  classNames: {
    paginationList: string;
    paginationItem: string;
    paginationItemDots: string;
    paginationItemSelected: string;
    paginationItemDisabled: string;
  };
}> = ({ totalAmount, itemsPerPage, currentPage, pageNeighbours, onSelectPage, classNames }) => {
  const [totalPages, setTotalPages] = useState<number>(Math.ceil(totalAmount / itemsPerPage));

  useEffect(() => {
    setTotalPages(Math.ceil(totalAmount / itemsPerPage));
  }, [totalAmount, itemsPerPage]);

  const isFirstPage = () => {
    return currentPage <= 1;
  };

  const isLastPage = () => {
    return currentPage >= totalPages;
  };

  const fetchPageNumbers = () => {
    const range = Array(totalPages)
      .fill(0)
      .map((_, index) => index + 1);
    return range.reduce((pages: Array<number | string>, page: number) => {
      if (page === 1 || page === totalPages) {
        return [...pages, page];
      }

      if (page - pageNeighbours <= currentPage && page + pageNeighbours >= currentPage) {
        return [...pages, page];
      }

      if (pages[pages.length - 1] !== DOTS) {
        return [...pages, DOTS];
      }

      return pages;
    }, []);
  };

  if (totalPages <= 1) return null;

  return (
    <ul className={classNames.paginationList}>
      <li
        onClick={!isFirstPage() ? () => onSelectPage(currentPage - 1) : undefined}
        className={`${classNames.paginationItem} ${isFirstPage() ? classNames.paginationItemDisabled : ''}`}
      >
        «
      </li>
      {fetchPageNumbers().map((page, i) => {
        if (typeof page === 'string')
          return (
            <li key={i} className={`${classNames.paginationItem} ${classNames.paginationItemDots}`}>
              {page}
            </li>
          );

        return (
          <li
            key={i}
            onClick={currentPage !== page ? () => onSelectPage(page) : undefined}
            className={`${classNames.paginationItem} ${currentPage === page ? classNames.paginationItemSelected : ''}`}
          >
            {page}
          </li>
        );
      })}
      <li
        onClick={!isLastPage() ? () => onSelectPage(currentPage + 1) : undefined}
        className={`${classNames.paginationItem} ${isLastPage() ? classNames.paginationItemDisabled : ''}`}
      >
        »
      </li>
    </ul>
  );
};

export default Pagination;
