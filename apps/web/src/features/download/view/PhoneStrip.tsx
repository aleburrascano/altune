import { deriveBarDisplay, spokenSummary } from '@features/download/core/barDisplay';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { useDownloadsList } from '@features/download/view/ListControl';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

const SMALL_ICON_PX = 16;

interface StripProps {
  items: readonly ShownDownload[];
}

function Strip({ items }: StripProps) {
  const { openList, focusHome } = useDownloadsList();
  const strip = useFocusHome<HTMLDivElement>(focusHome);
  const display = deriveBarDisplay(items);
  return (
    <div ref={strip} className="mini-dl-area">
      <InterruptedNotice />
      <ActionButton
        action="acquisition.list.open"
        className="mini-dl"
        aria-haspopup="dialog"
        aria-label={`${spokenSummary(display)}. ${strings.download.bar.open.hint}`}
        onAct={openList}
      >
        <Icon name={display.phase === 'failed' ? 'errorCircle' : 'download'} size={SMALL_ICON_PX} />
        <span>{display.heading}</span>
        <Steps phase={display.phase} />
      </ActionButton>
    </div>
  );
}

export function DownloadsStrip() {
  const { items } = useDownloads();
  return items.length === 0 ? null : <Strip items={items} />;
}
