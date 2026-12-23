import type { ReactNode, RefObject } from 'react';

export interface RowPlace {
  readonly 'data-row-id': string;
  readonly 'aria-setsize': number;
  readonly 'aria-posinset': number;
}

interface LongListProps<Row> {
  className: string;
  rows: readonly Row[];
  rowId: (row: Row) => string;
  hasControls: (row: Row) => boolean;
  scroller: RefObject<HTMLElement>;
  children: (row: Row, place: RowPlace) => ReactNode;
}

export function LongList<Row>({ className }: LongListProps<Row>) {
  return <ul className={className} />;
}
