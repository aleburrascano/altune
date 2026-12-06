import { canMoveDown, canMoveUp } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';

export type QueueActions = Pick<Player, 'jumpTo' | 'moveEntry' | 'removeEntry'>;

interface QueueListProps {
  snapshot: PlayerSnapshot;
  actions: QueueActions;
}

export function QueueList({ snapshot, actions }: QueueListProps) {
  const upcoming = snapshot.queue.map((track, index) => ({ track, index }));
  const rows = upcoming.filter(({ index }) => index > snapshot.currentIndex);
  if (rows.length === 0) return <p className="muted">Nothing is queued after this track.</p>;
  return (
    <ol className="result-list" aria-label="Up next">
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
              aria-label={`Play ${track.title} now`}
              onClick={() => {
                actions.jumpTo(index);
              }}
            >
              Play
            </button>
            <button
              type="button"
              className="button"
              aria-label={`Move ${track.title} up`}
              disabled={!canMoveUp(snapshot, index)}
              onClick={() => {
                actions.moveEntry(index, index - 1);
              }}
            >
              Up
            </button>
            <button
              type="button"
              className="button"
              aria-label={`Move ${track.title} down`}
              disabled={!canMoveDown(snapshot, index)}
              onClick={() => {
                actions.moveEntry(index, index + 1);
              }}
            >
              Down
            </button>
            <button
              type="button"
              className="button"
              aria-label={`Remove ${track.title} from the queue`}
              onClick={() => {
                actions.removeEntry(index);
              }}
            >
              Remove
            </button>
          </div>
        </li>
      ))}
    </ol>
  );
}
