import type { BarDisplay } from '@features/download/core/barDisplay';
import { createContext, useContext } from 'react';

export interface Dock {
  readonly display: BarDisplay | null;
  readonly isOpen: boolean;
  readonly saidRefusals: Map<string, string>;
  readonly openList: () => void;
  readonly focusHome: () => void;
}

export const DockContext = createContext<Dock | null>(null);

export function useDock(): Dock {
  const dock = useContext(DockContext);
  if (dock === null) throw new Error('the downloads card and strip need a DownloadsDock above');
  return dock;
}
