import { drawnParts } from '@shared/longList/core/drawnParts';
import { useListInView } from '@shared/longList/view/useListInView';
import type { ReactNode, RefObject } from 'react';
import { Fragment, useLayoutEffect, useMemo, useRef } from 'react';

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

interface SkippedRowsProps {
  height: number;
}

function SkippedRows({ height }: SkippedRowsProps) {
  const strip = useRef<HTMLLIElement>(null);
  useLayoutEffect(() => {
    if (strip.current !== null) strip.current.style.height = `${String(height)}px`;
  }, [height]);
  return <li ref={strip} aria-hidden="true" className="skipped-rows" />;
}

export function LongList<Row>({
  className,
  rows,
  rowId,
  hasControls,
  scroller,
  children,
}: LongListProps<Row>) {
  const ids = useMemo(() => rows.map(rowId), [rows, rowId]);
  const tabStops = useMemo(
    () =>
      rows.map((row, index) => (hasControls(row) ? index : null)).filter((index) => index !== null),
    [rows, hasControls],
  );
  const { list, inView } = useListInView(scroller, ids);
  return (
    <ul ref={list} className={className}>
      {drawnParts({ ...inView, tabStops }).map((part) => {
        if (part.kind === 'skipped') {
          return <SkippedRows key={`after-${ids[part.after] ?? ''}`} height={part.height} />;
        }
        const row = rows[part.index];
        const id = ids[part.index];
        if (row === undefined || id === undefined) return null;
        const place = {
          'data-row-id': id,
          'aria-setsize': rows.length,
          'aria-posinset': part.index + 1,
        };
        return <Fragment key={`row-${id}`}>{children(row, place)}</Fragment>;
      })}
    </ul>
  );
}
