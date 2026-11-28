import TrackPlayer from 'react-native-track-player';

import { createEnsurePlayerSetup } from '@features/player/adapters/native/initPlayer';

export const ensurePlayerSetup = createEnsurePlayerSetup(TrackPlayer);
