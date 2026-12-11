import { playButtonIcon, playButtonLabel } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { Icon } from '@shared/icons';

export type TransportActions = Pick<Player, 'toggle' | 'skipNext' | 'skipPrevious'>;

interface TransportButtonsProps {
  snapshot: PlayerSnapshot;
  actions: TransportActions;
}

export function TransportButtons({ snapshot, actions }: TransportButtonsProps) {
  return (
    <div className="player-transport">
      <button
        type="button"
        className="button"
        onClick={() => {
          actions.skipPrevious();
        }}
      >
        <Icon name="previous" size={16} />
        Previous
      </button>
      <button
        type="button"
        className="button button-primary"
        onClick={() => {
          actions.toggle();
        }}
      >
        <Icon name={playButtonIcon(snapshot)} size={16} />
        {playButtonLabel(snapshot)}
      </button>
      <button
        type="button"
        className="button"
        onClick={() => {
          actions.skipNext();
        }}
      >
        <Icon name="next" size={16} />
        Next
      </button>
    </div>
  );
}
