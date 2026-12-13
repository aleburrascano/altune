import { canMoveDown, canMoveUp } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { Thumb } from '@shared/ui';

type QueueActions = Pick<Player, 'jumpTo' | 'moveEntry' | 'removeEntry'>;

interface QueueListProps {
  snapshot: PlayerSnapshot;
  actions: QueueActions;
}

const ICON_PX = 18;

export function QueueList({ snapshot, actions }: QueueListProps) {
  const rows = snapshot.queue
    .map((track, index) => ({ track, index }))
    .filter(({ index }) => index > snapshot.currentIndex);
  if (rows.length === 0) return <p className="muted">{strings.playback.queue.empty}</p>;
  return (
    <ol className="queue" aria-label={strings.playback.queue.upNext.title}>
      {rows.map(({ track, index }) => (
        <li key={`${track.key}-${String(index)}`}>
          <Thumb url={track.artworkUrl} round="square" />
          <div className="min-w-0">
            <span className="q-name ellipsis">{track.title}</span>
            <span className="q-sub ellipsis">{track.artist}</span>
          </div>
          <div className="q-acts">
            <ActionButton
              action="queue.item.play"
              className="icon-btn sm"
              aria-label={strings.playback.queue.play.label({ title: track.title })}
              onAct={() => {
                actions.jumpTo(index);
              }}
            >
              <Icon name="play" size={ICON_PX} />
            </ActionButton>
            <ActionButton
              action="queue.item.earlier"
              className="icon-btn sm"
              aria-label={strings.playback.queue.earlier.label({ title: track.title })}
              title={strings.playback.queue.earlier.action}
              disabled={!canMoveUp(snapshot, index)}
              onAct={() => {
                actions.moveEntry(index, index - 1);
              }}
            >
              <Icon name="chevronUp" size={ICON_PX} />
            </ActionButton>
            <ActionButton
              action="queue.item.later"
              className="icon-btn sm"
              aria-label={strings.playback.queue.later.label({ title: track.title })}
              title={strings.playback.queue.later.action}
              disabled={!canMoveDown(snapshot, index)}
              onAct={() => {
                actions.moveEntry(index, index + 1);
              }}
            >
              <Icon name="chevronDown" size={ICON_PX} />
            </ActionButton>
            <ActionButton
              action="queue.item.remove"
              className="icon-btn sm"
              aria-label={strings.playback.queue.remove.label({ title: track.title })}
              title={strings.playback.queue.remove.action}
              onAct={() => {
                actions.removeEntry(index);
              }}
            >
              <Icon name="removeCircle" size={ICON_PX} />
            </ActionButton>
          </div>
        </li>
      ))}
    </ol>
  );
}
