import { installAppErrorReporting } from '@shared/telemetry';
import { partialOf } from '@testing/typedDoubles';

type Handler = (error: unknown, isFatal?: boolean) => void;

interface Host {
  ErrorUtils?: unknown;
  window?: unknown;
}

const host = partialOf<Host>(globalThis);
const original = { ErrorUtils: host.ErrorUtils, window: host.window };

afterEach(() => {
  host.ErrorUtils = original.ErrorUtils;
  host.window = original.window;
});

describe('installAppErrorReporting', () => {
  it('replaces the native global handler with one that still calls the one it replaced', () => {
    const previous = jest.fn();
    let current: Handler = previous;
    host.ErrorUtils = {
      getGlobalHandler: () => current,
      setGlobalHandler: (next: Handler) => {
        current = next;
      },
    };
    host.window = undefined;

    installAppErrorReporting();
    const error = new Error('native crash');
    current(error, true);

    expect(current).not.toBe(previous);
    expect(previous).toHaveBeenCalledWith(error, true);
  });

  it('listens for window errors where a window exists', () => {
    const types: string[] = [];
    host.ErrorUtils = undefined;
    host.window = { addEventListener: (type: string) => types.push(type) };

    installAppErrorReporting();

    expect(types).toEqual(['error']);
  });
});
