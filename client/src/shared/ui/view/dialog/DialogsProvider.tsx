import { createContext, use, type ReactNode } from 'react';

import type { Dialogs } from '@shared/ui/ports/dialogs';

const DialogsContext = createContext<Dialogs | null>(null);

interface DialogsProviderProps {
  dialogs: Dialogs;
  children: ReactNode;
}

export function DialogsProvider({ dialogs, children }: DialogsProviderProps) {
  return <DialogsContext.Provider value={dialogs}>{children}</DialogsContext.Provider>;
}

export function useDialogs(): Dialogs {
  const dialogs = use(DialogsContext);
  if (dialogs === null) {
    throw new Error('useDialogs needs a DialogsProvider above it');
  }
  return dialogs;
}
