import type { ListenState } from '@features/playback/core/listenSignals';
import { IDLE_LISTEN, nextListenStep } from '@features/playback/core/listenSignals';
import type { QueueTrack } from '@features/playback/core/track';
import type { Player } from '@features/playback/ports/player';
import type { ListenedTrack, Telemetry } from '@shared/telemetry';
import { listenEvent } from '@shared/telemetry';

function listenedOf(track: QueueTrack): ListenedTrack {
  return {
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
