import { createContext, useContext } from 'react';

export interface DownloadsListControl {
  readonly isOpen: boolean;
  readonly openList: () => void;
  readonly focusHome: () => void;
}

export const ListControlContext = createContext<DownloadsListControl | null>(null);

export function useDownloadsList(): DownloadsListControl {
  const control = useContext(ListControlContext);
  if (control === null) throw new Error('the downloads card and strip need a DownloadsDock above');
  return control;
}
