import type { BarDisplay } from '@features/download/core/barDisplay';
import { openListLabel } from '@features/download/core/barDisplay';
import { BarHeading } from '@features/download/view/bar/BarHeading';
import { useDock } from '@features/download/view/dockContext';
import { InterruptedNotice } from '@features/download/view/InterruptedNotice';
import { PHASE_LOOK } from '@features/download/view/phaseLook';
import { Steps } from '@features/download/view/Steps';
import { useFocusHome } from '@features/download/view/useFocusHome';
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
        aria-label={openListLabel(display)}
        onAct={openList}
      >
        <Icon name={PHASE_LOOK[display.phase].icon} size={SMALL_ICON_PX} />
        <span className="dl-heading">
          <BarHeading display={display} />
        </span>
        <Steps phase={display.phase} />
      </ActionButton>
    </div>
  );
}

export function DownloadsStrip() {
  const { display } = useDock();
  return display === null ? null : <Strip display={display} />;
}
