import type { PlayerSnapshot } from '@features/playback/ports/player';
import { FailureNotice } from '@features/playback/view/FailureNotice';
import type { TransportActions } from '@features/playback/view/TransportButtons';
import { TransportButtons } from '@features/playback/view/TransportButtons';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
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
      <ActionButton
        action="player-ui.player.open"
        className="player-info"
        aria-label={strings.playback.mini.open.label({ title: current.title })}
        onAct={onOpen}
      >
        <Thumb url={current.artworkUrl} round="square" />
        <span className="result-main">
          <span className="result-title">{current.title}</span>
          <span className="muted result-line">{current.artist}</span>
        </span>
      </ActionButton>
      <TransportButtons snapshot={snapshot} actions={actions} />
      {snapshot.durationMs > 0 && (
        <progress
          className="player-progress"
          aria-label={strings.playback.progress.label}
          max={snapshot.durationMs}
          value={Math.min(snapshot.positionMs, snapshot.durationMs)}
        />
      )}
      {failure !== null && <FailureNotice failure={failure} onRetry={actions.retry} />}
    </section>
  );
}
