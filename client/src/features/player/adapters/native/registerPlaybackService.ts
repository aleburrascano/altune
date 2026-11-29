import TrackPlayer from 'react-native-track-player';

import { onSignOut } from '@shared/session';

import type { AudioReplacements } from '@features/player/ports/ports';
import { altuneWidgetBridge } from '@features/player/adapters/native/altuneWidgetBridge';
import {
  createPlaybackService,
  resetPlaybackForSignOut,
} from '@features/player/adapters/native/playbackService';

export function registerPlaybackService(audioReplaced: AudioReplacements): void {
  const playbackService = createPlaybackService({ widget: altuneWidgetBridge, audioReplaced });
  TrackPlayer.registerPlaybackService(() => playbackService);
  onSignOut(resetPlaybackForSignOut);
}
