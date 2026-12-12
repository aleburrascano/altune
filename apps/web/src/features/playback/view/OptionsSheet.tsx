import type { PlayerSnapshot } from '@features/playback/ports/player';
import type { PlayerOptionsActions } from '@features/playback/view/Options';
import { PlayerOptions } from '@features/playback/view/Options';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog } from '@shared/ui';

interface OptionsSheetProps {
  snapshot: PlayerSnapshot;
  actions: PlayerOptionsActions;
  onBack: () => void;
  onClose: () => void;
}

export function OptionsSheet({ snapshot, actions, onBack, onClose }: OptionsSheetProps) {
  return (
    <Dialog title={strings.playback.options.title} onClose={onClose}>
      <PlayerOptions snapshot={snapshot} actions={actions} />
      <div className="dialog-actions">
        <ActionButton action="rate-sleep-volume.sheet.close" className="button" onAct={onBack}>
          {strings.playback.nowPlaying.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
