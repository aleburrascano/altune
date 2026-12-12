import type { DownloadEntry } from '@features/download/core/lifecycle';
import { phaseLabel } from '@features/download/core/phase';
import { RetryButton } from '@features/download/view/RetryButton';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Dialog, Thumb } from '@shared/ui';

interface DownloadsSheetProps {
  items: readonly DownloadEntry[];
  onClose: () => void;
}

interface DownloadRowProps {
  entry: DownloadEntry;
}

function DownloadRow({ entry }: DownloadRowProps) {
  return (
    <li className="result-row">
      <Thumb url={null} round="square" />
      <div className="result-main">
        <span className="result-title">{entry.title ?? strings.download.entry.untitled.title}</span>
        <span className="muted result-line">{entry.artist ?? ''}</span>
        <span className="result-line">{phaseLabel(entry.phase)}</span>
      </div>
      {entry.phase === 'failed' && <RetryButton entry={entry} />}
    </li>
  );
}

export function DownloadsSheet({ items, onClose }: DownloadsSheetProps) {
  return (
    <Dialog title={strings.download.list.title} onClose={onClose}>
      <ul className="result-list dialog-list" aria-live="polite">
        {items.map((entry) => (
          <DownloadRow key={entry.trackId} entry={entry} />
        ))}
      </ul>
      <div className="dialog-actions">
        <ActionButton action="acquisition.list.close" className="button" onAct={onClose}>
          {strings.download.list.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
