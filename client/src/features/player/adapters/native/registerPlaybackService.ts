import TrackPlayer from 'react-native-track-player';

import { onSignOut } from '@shared/session';

import { altuneWidgetBridge } from '@features/player/adapters/native/altuneWidgetBridge';
import {
  createPlaybackService,
  resetPlaybackForSignOut,
} from '@features/player/adapters/native/playbackService';

const playbackService = createPlaybackService({ widget: altuneWidgetBridge });

export function registerPlaybackService(): void {
  TrackPlayer.registerPlaybackService(() => playbackService);
  onSignOut(resetPlaybackForSignOut);
}
