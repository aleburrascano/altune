import type { FocusSource, Navigator } from '@shared/navigation';

export interface DiscoverEnv {
  navigator: Navigator;
  focus: FocusSource;
  dismissKeyboard: () => void;
}
