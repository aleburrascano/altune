import { useState } from 'react';
import { formatDuration } from '@shared/ui';
import { seconds } from '@features/playback/core/display';

interface ScrubberProps {
  positionMs: number;
  durationMs: number;
  onSeek: (positionMs: number) => void;
}

export function Scrubber({ positionMs, durationMs, onSeek }: ScrubberProps) {
  const [scrubbing, setScrubbing] = useState<number | null>(null);
  const shown = scrubbing ?? Math.min(positionMs, durationMs);

  function commit(): void {
    if (scrubbing === null) return;
    onSeek(scrubbing);
    setScrubbing(null);
  }

  return (
    <div className="player-scrubber">
      <span className="muted result-line">{formatDuration(seconds(shown))}</span>
      <input
        type="range"
        className="player-slider"
        aria-label="Seek"
        aria-valuetext={`${formatDuration(seconds(shown))} of ${formatDuration(seconds(durationMs))}`}
        min={0}
        max={durationMs}
        step={1000}
        value={shown}
        disabled={durationMs <= 0}
        onChange={(event) => {
          setScrubbing(event.currentTarget.valueAsNumber);
        }}
        onPointerUp={commit}
        onKeyUp={commit}
        onBlur={commit}
      />
      <span className="muted result-line">{formatDuration(seconds(durationMs))}</span>
    </div>
  );
}
