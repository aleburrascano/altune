import { canMoveDown, canMoveUp } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { strings } from '@generated/strings';

export type QueueActions = Pick<Player, 'jumpTo' | 'moveEntry' | 'removeEntry'>;

interface QueueListProps {
  snapshot: PlayerSnapshot;
  actions: QueueActions;
}

export function QueueList({ snapshot, actions }: QueueListProps) {
  const upcoming = snapshot.queue.map((track, index) => ({ track, index }));
  const rows = upcoming.filter(({ index }) => index > snapshot.currentIndex);
  if (rows.length === 0) return <p className="muted">{strings.playback.queue.empty}</p>;
  return (
    <ol className="result-list" aria-label={strings.playback.queue.upNext.title}>
      {rows.map(({ track, index }) => (
        <li key={`${track.key}-${String(index)}`} className="result-row">
          <div className="result-main">
            <span className="result-title">{track.title}</span>
            <span className="muted result-line">{track.artist}</span>
          </div>
          <div className="hit-controls">
            <button
              type="button"
              className="button"
              aria-label={strings.playback.queue.play.label({ title: track.title })}
              onClick={() => {
                actions.jumpTo(index);
              }}
            >
              {strings.playback.transport.play.action}
            </button>
            <button
              type="button"
              className="button"
              aria-label={strings.playback.queue.earlier.label({ title: track.title })}
              disabled={!canMoveUp(snapshot, index)}
              onClick={() => {
                actions.moveEntry(index, index - 1);
              }}
            >
              {strings.playback.queue.earlier.action}
            </button>
            <button
              type="button"
              className="button"
              aria-label={strings.playback.queue.later.label({ title: track.title })}
              disabled={!canMoveDown(snapshot, index)}
              onClick={() => {
                actions.moveEntry(index, index + 1);
              }}
            >
              {strings.playback.queue.later.action}
            </button>
            <button
              type="button"
              className="button"
              aria-label={strings.playback.queue.remove.label({ title: track.title })}
              onClick={() => {
                actions.removeEntry(index);
              }}
            >
              {strings.playback.queue.remove.action}
            </button>
          </div>
        </li>
      ))}
    </ol>
  );
}
