import type { FocusSource, Navigator } from '@shared/navigation';

export type DiscoverEnv = {
  navigator: Navigator;
  focus: FocusSource;
  dismissKeyboard: () => void;
};
