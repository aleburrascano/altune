type ChainUncaughtErrors = (onError: (error: unknown) => void) => void;

type ChainUnhandledRejections = (onRejection: (reason: unknown) => void) => void;

interface WindowErrorEvent {
  error?: unknown;
  message?: string;
}

interface WindowRejectionEvent {
  reason: unknown;
}

export interface WindowEvents {
  addEventListener(type: 'error', listener: (event: WindowErrorEvent) => void): void;
  addEventListener(
    type: 'unhandledrejection',
    listener: (event: WindowRejectionEvent) => void,
  ): void;
}

export function chainWindowUncaughtErrors(win: WindowEvents | undefined): ChainUncaughtErrors {
  return (onError) => {
    win?.addEventListener('error', (event) => {
      onError(event.error ?? new Error(event.message ?? 'window error'));
    });
  };
}

export function chainWindowUnhandledRejections(
  win: WindowEvents | undefined,
): ChainUnhandledRejections {
  return (onRejection) => {
    win?.addEventListener('unhandledrejection', (event) => onRejection(event.reason));
  };
}

function isWindowEvents(value: unknown): value is WindowEvents {
  return (
    typeof value === 'object' &&
    value !== null &&
    'addEventListener' in value &&
    typeof value.addEventListener === 'function'
  );
}

export function runtimeWindow(): WindowEvents | undefined {
  const candidate: unknown = 'window' in globalThis ? globalThis.window : undefined;
  return isWindowEvents(candidate) ? candidate : undefined;
}
