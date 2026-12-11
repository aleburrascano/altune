import { failureMessage } from '@features/playback/core/display';
import type { PlayerSnapshot } from '@features/playback/ports/player';
import type { TransportActions } from '@features/playback/view/TransportButtons';
import { TransportButtons } from '@features/playback/view/TransportButtons';
import { strings } from '@generated/strings';
import { Thumb } from '@shared/ui';

interface MiniPlayerActions extends TransportActions {
  retry: () => void;
}

interface MiniPlayerProps {
  snapshot: PlayerSnapshot;
  actions: MiniPlayerActions;
  onOpen: () => void;
}

export function MiniPlayer({ snapshot, actions, onOpen }: MiniPlayerProps) {
  const { current, failure } = snapshot;
  if (current === null) return null;
  return (
    <section aria-label={strings.playback.player.label} className="player-bar">
      <button
        type="button"
        className="player-info"
        aria-label={strings.playback.mini.open.label({ title: current.title })}
        onClick={onOpen}
      >
        <Thumb url={current.artworkUrl} round="square" />
        <span className="result-main">
          <span className="result-title">{current.title}</span>
          <span className="muted result-line">{current.artist}</span>
        </span>
      </button>
      <TransportButtons snapshot={snapshot} actions={actions} />
      {snapshot.durationMs > 0 && (
        <progress
          className="player-progress"
          aria-label={strings.playback.progress.label}
          max={snapshot.durationMs}
          value={Math.min(snapshot.positionMs, snapshot.durationMs)}
        />
      )}
      {failure !== null && (
        <div role="alert" className="notice">
          <p className="alert">{failureMessage(failure)}</p>
          <button type="button" className="button" onClick={actions.retry}>
            {strings.common.retry.action}
          </button>
        </div>
      )}
    </section>
  );
}
