import type { BarDisplay } from '@features/download/core/barDisplay';
import { spokenSummary } from '@features/download/core/barDisplay';
import { useDock } from '@features/download/view/dockContext';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

const SMALL_ICON_PX = 16;

interface StripProps {
  display: BarDisplay;
}

function Strip({ display }: StripProps) {
  const { openList, focusHome } = useDock();
  const strip = useFocusHome<HTMLDivElement>(focusHome);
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
        <span className="two-lines">{display.heading}</span>
        <Steps phase={display.phase} />
      </ActionButton>
    </div>
  );
}

export function DownloadsStrip() {
  const { display } = useDock();
  return display === null ? null : <Strip display={display} />;
}
