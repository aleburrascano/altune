import { createFocusControl, type Navigator } from '@shared/navigation';
import type { DiscoverEnv } from '@features/discovery/view/screenEnv';

export type RecordingNavigator = Navigator & { push: jest.Mock };

export interface TestEnv {
  env: DiscoverEnv;
  navigator: RecordingNavigator;
  dismissKeyboard: jest.Mock;
  focus: () => void;
}

function recordingNavigator(): RecordingNavigator {
  return { push: jest.fn(), replace: jest.fn(), back: jest.fn(), canGoBack: () => false };
}

export function discoverEnv(): TestEnv {
  const navigator = recordingNavigator();
  const dismissKeyboard = jest.fn();
  const control = createFocusControl();
  return {
    env: { navigator, focus: control.source, dismissKeyboard },
    navigator,
    dismissKeyboard,
    focus: () => {
      control.enter();
    },
  };
}
