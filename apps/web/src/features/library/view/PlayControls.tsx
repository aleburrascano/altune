import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface PlayControlsProps {
  busy: boolean;
  onPlayAll: () => void;
  onShuffle: () => void;
}

export function PlayControls({ busy, onPlayAll, onShuffle }: PlayControlsProps) {
  return (
    <>
      <ActionButton
        action="library-browse.play-all"
        className="button button-primary"
        disabled={busy}
        onAct={onPlayAll}
      >
        {busy ? strings.library.loading.status : strings.library.playAll.action}
      </ActionButton>
      <ActionButton
        action="library-browse.shuffle"
        className="button"
        disabled={busy}
        onAct={onShuffle}
      >
        {strings.library.shuffle.action}
      </ActionButton>
    </>
  );
}
