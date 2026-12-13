import { PlayerOptions } from '@features/playback/view/Options';
import { usePlayerPanel } from '@features/playback/view/PanelProvider';
import { usePlayer, usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog } from '@shared/ui';

export function PlayerOptionsDialog() {
  const player = usePlayer();
  const snapshot = usePlayerSnapshot();
  const panel = usePlayerPanel();
  if (!panel.optionsOpen || snapshot.current === null) return null;
  return (
    <Dialog title={strings.playback.options.title} onClose={panel.closeOptions}>
      <PlayerOptions snapshot={snapshot} actions={player} />
      <div className="dialog-actions">
        <ActionButton
          action="rate-sleep-volume.sheet.close"
          className="button"
          onAct={panel.closeOptions}
        >
          {strings.playback.nowPlaying.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
