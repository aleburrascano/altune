import { phaseLabel } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { offersClearFailed } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { ClearFailedButton } from '@features/download/view/ClearFailedButton';
import { DownloadError } from '@features/download/view/DownloadError';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { useDock } from '@features/download/view/dockContext';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { PHASE_LOOK } from '@features/download/view/phaseLook';
import { RefusalAnnouncer } from '@features/download/view/RefusalAnnouncer';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome, useFocusNext } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { Dialog } from '@shared/ui';
import { useCallback } from 'react';

const PILL_ICON_PX = 16;

interface ListSheetProps {
  onClose: () => void;
}

interface DownloadRowProps {
  item: ShownDownload;
  focusHome: () => void;
}

function DownloadRow({ item, focusHome }: DownloadRowProps) {
  const look = PHASE_LOOK[item.phase];
  const { error } = item;
  const row = useFocusNext<HTMLLIElement>(focusHome);
  return (
    <li ref={row} tabIndex={-1} className="dl-item">
      <div className="dl-words">
        <span className="name two-lines">{trackWords(item.title).title}</span>
        <span className="sub two-lines">{item.artist ?? ''}</span>
      </div>
      <span className={`pill ${look.tone}`}>
        <Icon name={look.icon} size={PILL_ICON_PX} />
        {phaseLabel(item.phase)}
      </span>
      <Steps phase={item.phase} />
      {error !== null && <DownloadError item={item} error={error} focusHome={focusHome} />}
    </li>
  );
}

export function ListSheet({ onClose }: ListSheetProps) {
  const { items } = useDownloads();
  const { focusHome } = useDock();
  const panel = useFocusHome<HTMLDivElement>(focusHome);
  const focusPanel = useCallback(() => panel.current?.focus(), [panel]);

  return (
    <Dialog title={strings.download.list.title} startsOn="panel" panelRef={panel} onClose={onClose}>
      <RefusalAnnouncer />
      <InterruptedNotice />
      <ul className="dl-list">
        {items.map((item) => (
          <DownloadRow key={item.trackId} item={item} focusHome={focusPanel} />
        ))}
      </ul>
      <div className="dialog-actions">
        {offersClearFailed(items) && <ClearFailedButton focusHome={focusPanel} />}
        <ActionButton action="acquisition.list.close" className="btn" onAct={onClose}>
          {strings.download.list.close.action}
        </ActionButton>
      </div>
    </Dialog>
  );
}
