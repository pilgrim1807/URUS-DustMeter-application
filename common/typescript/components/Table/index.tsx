/** @jsx jsx */
import { css, jsx } from '@emotion/react';
import React, { Children, createContext, CSSProperties, useCallback, useContext, useEffect, useState } from 'react';
import { CSSInterpolation } from '@emotion/serialize';

type ColumnLayout = (_: React.PropsWithChildren<{ title?: string | JSX.Element }>) => JSX.Element;

type TableContext = {
  columnLayout?: ColumnLayout;
  columnLabels: string[] | JSX.Element[];
  setLabels: (labels: string[] | JSX.Element[]) => void;
};

type Props<T extends object> = React.PropsWithChildren<
  T & {
    css?: CSSInterpolation;
    style?: CSSProperties;
  }
> &
  React.ComponentPropsWithoutRef<'div'>;

export type TableProps = Props<{
  columnLayout?: ColumnLayout;
  columns: string[];
}>;
export type TableHeaderProps = Props<{}>;
export type TableRowProps = Props<{}>;
export type TableColProps = Props<{}>;

const defaultContext: TableContext = {
  columnLabels: [],
  setLabels: () => {},
};

const context = createContext<TableContext>(defaultContext);

export const Table = ({ children, columns, columnLayout, ...props }: TableProps) => {
  const [tableState, setTableState] = useState(defaultContext);

  const setLabels = useCallback(
    (columnLabels: string[] | JSX.Element[]) => {
      setTableState({ ...tableState, columnLabels });
    },
    [tableState]
  );

  const gridTemplateColumns = columns.join(' ');
  const tableVariables = {
    '--table-grid-template-columns': gridTemplateColumns,
  };

  return (
    <context.Provider
      value={{
        ...tableState,
        setLabels,
        columnLayout,
      }}
    >
      <div {...props} style={tableVariables as {}}>
        {children}
      </div>
    </context.Provider>
  );
};

export const TableHeader = ({ css: sx, children, ...props }: TableHeaderProps) => {
  const { setLabels } = useContext(context);

  useEffect(() => {
    const labels = Children.map(children, (child) => {
      if (!React.isValidElement(child)) {
        return null;
      }
      return getElementTextContent(child);
    });

    setLabels(labels || []);
  }, [children]);

  return (
    <div css={([gridStyle, sx])} {...props}>
      {children}
    </div>
  );
};

export const TableHeaderCol = ({ css, children, ...props }: TableColProps) => {
  return (
    <div css={css} {...props}>
      {children}
    </div>
  );
};

export const TableRow = ({ css: sx, children, ...props }: TableRowProps) => {
  const { columnLabels, columnLayout } = useContext(context);

  return (
    <div css={([gridStyle, sx])} {...props}>
      {Children.map(children, (child, index) => {
        if (!React.isValidElement(child)) {
          return null;
        }
        if (columnLayout) {
          const Layout = columnLayout;
          return <Layout title={columnLabels[index]}>{child}</Layout>;
        }
        return child;
      })}
    </div>
  );
};

export const TableCol = ({ css, children, ...props }: TableColProps) => {
  return (
    <div css={css} {...props}>
      {children}
    </div>
  );
};

function getElementTextContent(elem: React.ReactElement | string): string {
  if (!elem) {
    return '';
  }
  if (typeof elem === 'string') {
    return elem;
  }

  const children = elem.props && elem.props.children;
  if (children instanceof Array) {
    return children.map(getElementTextContent).join('');
  }
  return getElementTextContent(children);
}

const gridStyle = css`
  display: grid;
  grid-template-columns: var(--table-grid-template-columns);
`;
