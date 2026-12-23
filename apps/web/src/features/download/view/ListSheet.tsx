import type { Phase } from '@features/download/core/phase';
import { phaseLabel } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { errorText } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { useDock } from '@features/download/view/dockContext';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { RetryButton } from '@features/download/view/RetryButton';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import { Dialog, Thumb } from '@shared/ui';
import { useCallback } from 'react';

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

interface ListSheetProps {
  onClose: () => void;
}

interface DownloadRowProps {
  entry: ShownDownload;
  focusHome: () => void;
}

function DownloadRow({ entry, focusHome }: DownloadRowProps) {
  const look = PHASE_LOOK[entry.phase];
  const { error } = entry;
  return (
    <li className="dl-item">
      <Thumb url={null} round="square" />
      <div className="dl-words">
        <span className="name ellipsis">{trackWords(entry.title).title}</span>
        <span className="sub ellipsis">{entry.artist ?? ''}</span>
      </div>
      <span className={`pill ${look.tone}`}>
        <Icon name={look.icon} size={PILL_ICON_PX} />
        {phaseLabel(entry.phase)}
      </span>
      <Steps phase={entry.phase} />
      {error !== null && <p className="dl-reason">{errorText(error)}</p>}
      {error?.kind === 'download' && (
        <RetryButton entry={entry} refusal={error.refusal} spoken focusHome={focusHome} />
      )}
    </li>
  );
}

export function ListSheet({ onClose }: ListSheetProps) {
  const { items } = useDownloads();
  const { focusHome } = useDock();
  const sheet = useFocusHome<HTMLDivElement>(focusHome);
  const focusDialog = useCallback(() => {
    sheet.current?.querySelector<HTMLElement>('[role="dialog"]')?.focus();
  }, [sheet]);
  return (
    <div ref={sheet} className="dl-sheet">
      <Dialog title={strings.download.list.title} onClose={onClose}>
        <InterruptedNotice />
        <ul className="dl-list">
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
    </div>
  );
}
