import { listenEvent } from '@shared/telemetry';
import type { ListenedTrack, Telemetry } from '@shared/telemetry';
import { IDLE_LISTEN, nextListenStep } from '@features/playback/core/listenSignals';
import type { ListenState } from '@features/playback/core/listenSignals';
import type { Player } from '@features/playback/ports/player';
import type { QueueTrack } from '@features/playback/core/track';

function listenedOf(track: QueueTrack): ListenedTrack {
  return {
    title: track.title,
    artist: track.artist,
    sourceKind: track.trackId === null ? 'preview' : 'library',
    trackId: track.trackId,
    surface: null,
    resultSignature: track.resultSignature,
    searchId: track.searchId,
  };
}

export function bindListenSignals(
  player: Pick<Player, 'getSnapshot' | 'subscribe'>,
  telemetry: Pick<Telemetry, 'record'>,
): () => void {
  let state: ListenState = IDLE_LISTEN;
  function observe(): void {
    const { current, phase, positionMs, durationMs } = player.getSnapshot();
    const step = nextListenStep(state, { track: current, phase, positionMs, durationMs });
    state = step.state;
    for (const signal of step.signals) {
      telemetry.record(listenEvent(signal.type, listenedOf(signal.track), signal.dwellMs));
    }
  }
  observe();
  return player.subscribe(observe);
}
