import { AppState } from 'react-native';

export type AppLifecycleState = 'active' | 'background' | 'inactive' | 'unknown' | 'extension';

type AppStateListener = (state: AppLifecycleState) => void;

export interface AppStateSource {
  current(): AppLifecycleState;
  onChange(listener: AppStateListener): () => void;
}

export interface AppStateHub {
  isActive(): boolean;
  subscribe(listener: AppStateListener): () => void;
}

export const nativeAppStateSource: AppStateSource = {
  current: () => AppState.currentState,
  onChange: (listener) => {
    const subscription = AppState.addEventListener('change', listener);
    return () => subscription.remove();
  },
};

export function createAppStateHub(source: AppStateSource): AppStateHub {
  return {
    isActive: () => source.current() === 'active',
    subscribe: (listener) =>
      source.onChange((state) => {
        listener(state);
      }),
  };
}
