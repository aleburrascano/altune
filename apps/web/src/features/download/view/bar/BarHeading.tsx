import type { BarDisplay } from '@features/download/core/barDisplay';
import { failedText } from '@features/download/core/barDisplay';

interface BarHeadingProps {
  display: BarDisplay;
}

export function BarHeading({ display }: BarHeadingProps) {
  return (
    <>
      <span className="two-lines">{display.summary}</span>{' '}
      {display.alsoFailed > 0 && (
        <span className="dl-failed-count">{failedText(display.alsoFailed)}</span>
      )}
    </>
  );
}
