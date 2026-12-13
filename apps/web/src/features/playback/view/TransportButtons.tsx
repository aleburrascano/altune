import { playButtonIcon, playButtonLabel, repeatLabel } from '@features/playback/core/display';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

type TransportActions = Pick<
  Player,
  'toggle' | 'skipNext' | 'skipPrevious' | 'toggleShuffle' | 'cycleRepeat'
>;

interface TransportButtonsProps {
  snapshot: PlayerSnapshot;
  actions: TransportActions;
}

const ICON_PX = 20;

export function TransportButtons({ snapshot, actions }: TransportButtonsProps) {
  return (
    <div className="buttons">
      <ActionButton
        action="player-ui.shuffle.toggle"
        className="icon-btn side"
        aria-label={strings.playback.shuffle.action}
        aria-pressed={snapshot.shuffled}
        onAct={actions.toggleShuffle}
      >
        <Icon name="shuffle" size={ICON_PX} />
      </ActionButton>
      <ActionButton
        action="player-ui.transport.previous"
        className="icon-btn side"
        aria-label={strings.playback.transport.previous.action}
        onAct={actions.skipPrevious}
      >
        <Icon name="previous" size={ICON_PX} />
      </ActionButton>
      <ActionButton
        action="player-ui.transport.toggle"
        className="play"
        aria-label={playButtonLabel(snapshot)}
        onAct={actions.toggle}
      >
        <Icon name={playButtonIcon(snapshot)} size={ICON_PX} />
      </ActionButton>
      <ActionButton
        action="player-ui.transport.next"
        className="icon-btn side"
        aria-label={strings.playback.transport.next.action}
        onAct={actions.skipNext}
      >
        <Icon name="next" size={ICON_PX} />
      </ActionButton>
      <ActionButton
        action="player-ui.repeat.cycle"
        className="icon-btn side"
        aria-label={repeatLabel(snapshot.repeat)}
        aria-pressed={snapshot.repeat !== 'off'}
        onAct={actions.cycleRepeat}
      >
        <Icon name={snapshot.repeat === 'one' ? 'repeatOne' : 'repeatAll'} size={ICON_PX} />
      </ActionButton>
    </div>
  );
}
