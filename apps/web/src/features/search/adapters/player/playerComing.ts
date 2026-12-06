import type { PlaybackPort } from '@features/search/ports/searchPorts';

const PLAYER_COMING_NOTICE = 'The player is coming soon. Playback will start from here.';

export function createPlayerComingPort(): PlaybackPort {
  return { play: () => ({ started: false, notice: PLAYER_COMING_NOTICE }) };
}
