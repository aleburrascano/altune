import { createAppStateHub, type AppLifecycleState, type AppStateSource } from '@shared/lifecycle';

type AppStateListener = (state: AppLifecycleState) => void;

export interface AppStateDriver {
  source: AppStateSource;
  change(next: AppLifecycleState): void;
  listenerCount(): number;
  reset(initial?: AppLifecycleState): void;
}

export function createAppStateDriver(initial: AppLifecycleState = 'active'): AppStateDriver {
  let state = initial;
  const listeners = new Set<AppStateListener>();
  return {
    source: {
      current: () => state,
      onChange: (listener) => {
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
    },
    change(next) {
      state = next;
      for (const listener of [...listeners]) listener(next);
    },
    listenerCount: () => listeners.size,
    reset(next = 'active') {
      state = next;
    },
  };
}

const testDriver = createAppStateDriver();

export const testAppState = createAppStateHub(testDriver.source);

export function driveAppState(initial: AppLifecycleState = 'active'): AppStateDriver {
  testDriver.reset(initial);
  return testDriver;
}

export function resetTestAppState(): void {
  testDriver.reset();
}
