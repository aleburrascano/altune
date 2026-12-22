import { failureText } from '@features/download/core/failureReason';
import type { DownloadEntry } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import { isFailed, phaseLabel } from '@features/download/core/phase';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { RetryButton } from '@features/download/view/RetryButton';
import { Steps } from '@features/download/view/Steps';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import { Dialog, Thumb } from '@shared/ui';

const PILL_ICON_PX = 16;

interface PhaseLook {
  readonly tone: 'ok' | 'bad' | 'busy';
  readonly icon: IconName;
}

const PHASE_LOOK: Readonly<Record<Phase, PhaseLook>> = {
  finding: { tone: 'busy', icon: 'download' },
  downloading: { tone: 'busy', icon: 'download' },
  finishing: { tone: 'busy', icon: 'download' },
  done: { tone: 'ok', icon: 'checkCircle' },
  failed: { tone: 'bad', icon: 'errorCircle' },
  retrying: { tone: 'bad', icon: 'errorCircle' },
};

interface DownloadsSheetProps {
  items: readonly DownloadEntry[];
  onClose: () => void;
}

interface DownloadRowProps {
  entry: DownloadEntry;
  reason: string | undefined;
}

function DownloadRow({ entry, reason }: DownloadRowProps) {
  const look = PHASE_LOOK[entry.phase];
  const failed = isFailed(entry.phase);
  return (
    <li className="dl-item">
      <Thumb url={null} round="square" />
      <div className="ellipsis">
        <span className="name ellipsis">
          {entry.title ?? strings.download.entry.untitled.title}
        </span>
        <span className="sub ellipsis">{entry.artist ?? ''}</span>
        {failed && reason !== undefined && <span className="sub">{failureText(reason)}</span>}
      </div>
      <span className={`pill ${look.tone}`}>
        <Icon name={look.icon} size={PILL_ICON_PX} />
        {phaseLabel(entry.phase)}
      </span>
      <Steps phase={entry.phase} />
      {failed && <RetryButton entry={entry} />}
    </li>
  );
}

export function DownloadsSheet({ items, onClose }: DownloadsSheetProps) {
  const { stream, reasons } = useDownloads();
  return (
    <Dialog title={strings.download.list.title} onClose={onClose}>
      {stream === 'down' && (
        <p role="status" className="notice">
          {strings.download.bar.interrupted.status}
        </p>
      )}
      <ul className="dl-list" aria-live="polite">
        {items.map((entry) => (
          <DownloadRow key={entry.trackId} entry={entry} reason={reasons[entry.trackId]} />
        ))}
      </ul>
      <div className="dialog-actions">
        <ActionButton action="acquisition.list.close" className="btn" onAct={onClose}>
          {strings.download.list.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
