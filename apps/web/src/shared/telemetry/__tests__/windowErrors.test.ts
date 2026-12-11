import type { ClientErrorSource, ErrorEventLike, RejectionEventLike } from '@shared/telemetry';
import { installWindowErrorReporting } from '@shared/telemetry';
import { describe, expect, it } from 'vitest';

interface Handlers {
  error: ((event: ErrorEventLike) => void) | null;
  rejection: ((event: RejectionEventLike) => void) | null;
}

interface Reported {
  readonly error: unknown;
  readonly source: ClientErrorSource;
}

describe('the window error reporting', () => {
  it('reports an uncaught error and an unhandled rejection, and stops when told', () => {
    const reported: Reported[] = [];
    const handlers: Handlers = { error: null, rejection: null };
    const stop = installWindowErrorReporting(
      {
        addEventListener: (type: 'error' | 'unhandledrejection', listener: never) => {
          if (type === 'error') handlers.error = listener;
          else handlers.rejection = listener;
        },
        removeEventListener: (type: 'error' | 'unhandledrejection') => {
          if (type === 'error') handlers.error = null;
          else handlers.rejection = null;
        },
      },
      (error, source) => reported.push({ error, source }),
    );
    const boom = new Error('boom');
    handlers.error?.({ error: boom, message: 'ignored' });
    handlers.rejection?.({ reason: 'nope' });

    expect(reported).toEqual([
      { error: boom, source: 'uncaught' },
      { error: 'nope', source: 'unhandled_rejection' },
    ]);
    stop();
    expect(handlers).toEqual({ error: null, rejection: null });
  });

  it('reports a window error that carries no error object by its message', () => {
    const reported: Reported[] = [];
    const handlers: Handlers = { error: null, rejection: null };
    installWindowErrorReporting(
      {
        addEventListener: (type: 'error' | 'unhandledrejection', listener: never) => {
          if (type === 'error') handlers.error = listener;
          else handlers.rejection = listener;
        },
        removeEventListener: () => undefined,
      },
      (error, source) => reported.push({ error, source }),
    );
    handlers.error?.({ message: 'Script error.' });
    expect(reported[0]?.error).toMatchObject({ message: 'Script error.' });
  });
});
