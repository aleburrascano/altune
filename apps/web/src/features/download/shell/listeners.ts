import type { DownloadLog } from '@features/download/ports/downloadPorts';

interface Account {
  hasLeft: boolean;
}

export interface Listeners {
  readonly subscribe: (listener: () => void) => () => void;
  readonly tellAll: () => void;
  readonly whileSigningOut: (act: () => void) => void;
}

function kindOf(error: unknown): string {
  return error instanceof Error ? error.name : typeof error;
}

export function createListeners(log: DownloadLog): Listeners {
  const listeners = new Set<() => void>();
  let account: Account = { hasLeft: false };

  function tell(listener: () => void, toldFor: Account): void {
    try {
      listener();
    } catch (error) {
      if (toldFor.hasLeft) return;
      log.warn(`[download] a screen broke when it was told of a change (${kindOf(error)})`);
    }
  }

  return {
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    tellAll: () => {
      const toldFor = account;
      listeners.forEach((listener) => {
        tell(listener, toldFor);
      });
    },
    whileSigningOut: (act) => {
      account.hasLeft = true;
      act();
      account = { hasLeft: false };
    },
  };
}
