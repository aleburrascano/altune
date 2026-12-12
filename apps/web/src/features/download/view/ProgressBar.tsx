import { deriveBarDisplay } from '@features/download/core/barDisplay';
import type { DownloadEntry } from '@features/download/core/lifecycle';
import { IN_FLIGHT_PHASES } from '@features/download/core/phase';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface DownloadsBarProps {
  items: readonly DownloadEntry[];
  onOpen: () => void;
}

function segmentClass(index: number, activeIndex: number): string {
  if (index > activeIndex) return 'downloads-segment';
  return index === activeIndex
    ? 'downloads-segment downloads-segment-filled downloads-segment-active'
    : 'downloads-segment downloads-segment-filled';
}

export function DownloadsBar({ items, onOpen }: DownloadsBarProps) {
  const display = deriveBarDisplay(items);
  return (
    <ActionButton
      action="acquisition.list.open"
      className="downloads-bar"
      aria-haspopup="dialog"
      onAct={onOpen}
    >
      <span className="downloads-text">
        <span className="result-title">{display.heading}</span>
        <span className="muted result-line">{display.label}</span>
        <span className="sr-only">. {strings.download.bar.open.hint}</span>
      </span>
      <span className="downloads-segments" aria-hidden="true">
        {IN_FLIGHT_PHASES.map((phase, index) => (
          <span key={phase} className={segmentClass(index, display.activeIndex)} />
        ))}
      </span>
    </ActionButton>
  );
}
