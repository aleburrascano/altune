import { playButtonIcon, playButtonLabel } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

export type TransportActions = Pick<Player, 'toggle' | 'skipNext' | 'skipPrevious'>;

interface TransportButtonsProps {
  snapshot: PlayerSnapshot;
  actions: TransportActions;
}

export function TransportButtons({ snapshot, actions }: TransportButtonsProps) {
  return (
    <div className="player-transport">
      <ActionButton
        action="player-ui.transport.previous"
        className="button"
        onAct={() => {
          actions.skipPrevious();
        }}
      >
        <Icon name="previous" size={16} />
        {strings.playback.transport.previous.action}
      </ActionButton>
      <ActionButton
        action="player-ui.transport.toggle"
        className="button button-primary"
        onAct={() => {
          actions.toggle();
        }}
      >
        <Icon name={playButtonIcon(snapshot)} size={16} />
        {playButtonLabel(snapshot)}
      </ActionButton>
      <ActionButton
        action="player-ui.transport.next"
        className="button"
        onAct={() => {
          actions.skipNext();
        }}
      >
        <Icon name="next" size={16} />
        {strings.playback.transport.next.action}
      </ActionButton>
    </div>
  );
}
