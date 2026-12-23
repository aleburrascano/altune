import { deriveBarDisplay } from '@features/download/core/barDisplay';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { useDownloadsList } from '@features/download/view/ListControl';
import { Steps } from '@features/download/view/Steps';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

const SMALL_ICON_PX = 16;

export function DownloadsStrip() {
  const { items } = useDownloads();
  const { openList } = useDownloadsList();
  if (items.length === 0) return null;
  const display = deriveBarDisplay(items);
  const summary = strings.download.bar.summary.label({
    heading: display.heading,
    phase: display.label,
  });
  return (
    <div className="mini-dl-area">
      <InterruptedNotice />
      <ActionButton
        action="acquisition.list.open"
        className="mini-dl"
        aria-haspopup="dialog"
        aria-label={`${summary}. ${strings.download.bar.open.hint}`}
        onAct={openList}
      >
        <Icon name={display.phase === 'failed' ? 'errorCircle' : 'download'} size={SMALL_ICON_PX} />
        <span>{display.heading}</span>
        <Steps phase={display.phase} />
      </ActionButton>
    </div>
  );
}
