import type { PlayerSnapshot } from '@features/playback/ports/player';
import type { QueueActions } from '@features/playback/view/QueueList';
import { QueueList } from '@features/playback/view/QueueList';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog } from '@shared/ui';

interface QueueSheetProps {
  snapshot: PlayerSnapshot;
  actions: QueueActions;
  onBack: () => void;
  onClose: () => void;
}

export function QueueSheet({ snapshot, actions, onBack, onClose }: QueueSheetProps) {
  return (
    <Dialog title={strings.playback.queue.upNext.title} onClose={onClose}>
      <QueueList snapshot={snapshot} actions={actions} />
      <div className="dialog-actions">
        <ActionButton action="queue.sheet.close" className="button" onAct={onBack}>
          {strings.playback.nowPlaying.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
