import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

interface PlayControlsProps {
  busy: boolean;
  primary?: boolean;
  onPlayAll: () => void;
  onShuffle: () => void;
}

export function PlayControls({ busy, primary = false, onPlayAll, onShuffle }: PlayControlsProps) {
  return (
    <>
      <ActionButton
        action="library-browse.play-all"
        className={primary ? 'btn btn-primary' : 'btn'}
        disabled={busy}
        onAct={onPlayAll}
      >
        <Icon name="play" size={18} />
        {busy ? strings.library.loading.status : strings.library.playAll.action}
      </ActionButton>
      <ActionButton
        action="library-browse.shuffle"
        className="btn"
        disabled={busy}
        onAct={onShuffle}
      >
        <Icon name="shuffle" size={18} />
        {strings.library.shuffle.action}
      </ActionButton>
    </>
  );
}
