import { strings } from '@generated/strings';

interface PlayControlsProps {
  busy: boolean;
  onPlayAll: () => void;
  onShuffle: () => void;
}

export function PlayControls({ busy, onPlayAll, onShuffle }: PlayControlsProps) {
  return (
    <>
      <button type="button" className="button button-primary" disabled={busy} onClick={onPlayAll}>
        {busy ? strings.library.loading.status : strings.library.playAll.action}
      </button>
      <button type="button" className="button" disabled={busy} onClick={onShuffle}>
        {strings.library.shuffle.action}
      </button>
    </>
  );
}
