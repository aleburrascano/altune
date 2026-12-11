import { createPageLifecycle } from '@shared/telemetry';
import { describe, expect, it } from 'vitest';

const ONE_VISIBILITY_AND_ONE_PAGEHIDE = 2;

interface FakeListenerHost {
  readonly listeners: Map<string, () => void>;
  addEventListener(type: string, listener: () => void): void;
  removeEventListener(type: string): void;
}

function host(): FakeListenerHost {
  const listeners = new Map<string, () => void>();
  return {
    listeners,
    addEventListener: (type, listener) => {
      listeners.set(type, listener);
    },
    removeEventListener: (type) => {
      listeners.delete(type);
    },
  };
}

describe('the page lifecycle', () => {
  it('tells when the page is hidden, by visibility or by leaving', () => {
    const doc = host();
    const win = host();
    let visibility = 'visible';
    const lifecycle = createPageLifecycle({
      document: {
        addEventListener: doc.addEventListener,
        removeEventListener: doc.removeEventListener,
        get visibilityState() {
          return visibility;
        },
      },
      window: win,
    });
    let hidden = 0;
    const stop = lifecycle.onHidden(() => {
      hidden += 1;
    });

    doc.listeners.get('visibilitychange')?.();
    expect(hidden).toBe(0);
    visibility = 'hidden';
    doc.listeners.get('visibilitychange')?.();
    win.listeners.get('pagehide')?.();
    expect(hidden).toBe(ONE_VISIBILITY_AND_ONE_PAGEHIDE);

    stop();
    expect(doc.listeners.size + win.listeners.size).toBe(0);
  });

  it('tells when the page is visible again or the network is back', () => {
    const doc = host();
    const win = host();
    let visibility = 'hidden';
    const lifecycle = createPageLifecycle({
      document: {
        addEventListener: doc.addEventListener,
        removeEventListener: doc.removeEventListener,
        get visibilityState() {
          return visibility;
        },
      },
      window: win,
    });
    let shown = 0;
    lifecycle.onVisible(() => {
      shown += 1;
    });

    doc.listeners.get('visibilitychange')?.();
    expect(shown).toBe(0);
    visibility = 'visible';
    doc.listeners.get('visibilitychange')?.();
    win.listeners.get('online')?.();
    expect(shown).toBe(ONE_VISIBILITY_AND_ONE_PAGEHIDE);
  });
});
