import { playButtonLabel } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';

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
        Previous
      </button>
      <button
        type="button"
        className="button button-primary"
        onClick={() => {
          actions.toggle();
        }}
      >
        {playButtonLabel(snapshot)}
      </button>
      <button
        type="button"
        className="button"
        onClick={() => {
          actions.skipNext();
        }}
      >
        Next
      </button>
    </div>
  );
}
