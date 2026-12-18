import type { ReactNode } from 'react';
import { createContext, useCallback, useContext, useRef } from 'react';

export interface RowWatch {
  add(row: Element): void;
  forget(row: Element): void;
}

const NO_WATCH: RowWatch = {
  add: () => undefined,
  forget: () => undefined,
};

const RowWatchContext = createContext<RowWatch>(NO_WATCH);

interface WatchedRowsProps {
  watch: RowWatch;
  children: ReactNode;
}

export function WatchedRows({ watch, children }: WatchedRowsProps) {
  return <RowWatchContext.Provider value={watch}>{children}</RowWatchContext.Provider>;
}

export function useWatchedRow(): (row: Element | null) => void {
  const watch = useContext(RowWatchContext);
  const shown = useRef<Element | null>(null);
  return useCallback(
    (row: Element | null) => {
      if (shown.current !== null) watch.forget(shown.current);
      shown.current = row;
      if (row !== null) watch.add(row);
    },
    [watch],
  );
}
