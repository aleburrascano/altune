import { failureText } from '@features/download/core/failureReason';
import type { Phase } from '@features/download/core/phase';
import { phaseLabel } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { RetryButton } from '@features/download/view/RetryButton';
import { Steps } from '@features/download/view/Steps';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import { Dialog, Thumb } from '@shared/ui';
import { useCallback, useRef } from 'react';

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
  items: readonly ShownDownload[];
  onClose: () => void;
}

interface DownloadRowProps {
  entry: ShownDownload;
  focusHome: () => void;
}

function DownloadRow({ entry, focusHome }: DownloadRowProps) {
  const look = PHASE_LOOK[entry.phase];
  const { failure } = entry;
  return (
    <li className="dl-item">
      <Thumb url={null} round="square" />
      <div className="dl-words">
        <span className="name ellipsis">
          {entry.title ?? strings.download.entry.untitled.title}
        </span>
        <span className="sub ellipsis">{entry.artist ?? ''}</span>
      </div>
      <span className={`pill ${look.tone}`}>
        <Icon name={look.icon} size={PILL_ICON_PX} />
        {phaseLabel(entry.phase)}
      </span>
      <Steps phase={entry.phase} />
      {failure !== null && <p className="dl-reason">{failureText(failure)}</p>}
      {failure?.kind === 'download' && (
        <RetryButton entry={entry} refusal={failure.refusal} spoken focusHome={focusHome} />
      )}
    </li>
  );
}

export function DownloadsSheet({ items, onClose }: DownloadsSheetProps) {
  const list = useRef<HTMLUListElement>(null);
  const focusDialog = useCallback(() => {
    list.current?.closest<HTMLElement>('[role="dialog"]')?.focus();
  }, []);
  return (
    <Dialog title={strings.download.list.title} onClose={onClose}>
      <InterruptedNotice />
      <ul ref={list} className="dl-list">
        {items.map((entry) => (
          <DownloadRow key={entry.trackId} entry={entry} focusHome={focusDialog} />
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
