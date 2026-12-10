import type { PageLifecycle, Scheduler } from '@shared/telemetry/ports/telemetry';

export interface EventHost {
  addEventListener(type: string, listener: () => void): void;
  removeEventListener(type: string, listener: () => void): void;
}

export interface LifecycleTarget {
  readonly document: EventHost & { readonly visibilityState: string };
  readonly window: EventHost;
}

export function createPageLifecycle(target: LifecycleTarget): PageLifecycle {
  function onHidden(listener: () => void): () => void {
    function onVisibility(): void {
      if (target.document.visibilityState === 'hidden') listener();
    }
    target.document.addEventListener('visibilitychange', onVisibility);
    target.window.addEventListener('pagehide', listener);
    return () => {
      target.document.removeEventListener('visibilitychange', onVisibility);
      target.window.removeEventListener('pagehide', listener);
    };
  }

  function onVisible(listener: () => void): () => void {
    function onVisibility(): void {
      if (target.document.visibilityState === 'visible') listener();
    }
    target.document.addEventListener('visibilitychange', onVisibility);
    target.window.addEventListener('online', listener);
    return () => {
      target.document.removeEventListener('visibilitychange', onVisibility);
      target.window.removeEventListener('online', listener);
    };
  }

  return { onHidden, onVisible };
}

export function createBrowserScheduler(): Scheduler {
  return {
    after: (ms, run) => {
      const handle = setTimeout(run, ms);
      return () => {
        clearTimeout(handle);
      };
    },
  };
}
