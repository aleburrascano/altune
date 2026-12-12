import { seconds } from '@features/playback/core/display';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { formatDuration } from '@shared/ui';
import { useState } from 'react';

interface ScrubberProps {
  positionMs: number;
  durationMs: number;
  onSeek: (positionMs: number) => void;
}

export function Scrubber({ positionMs, durationMs, onSeek }: ScrubberProps) {
  const perform = usePerformAction();
  const [scrubbing, setScrubbing] = useState<number | null>(null);
  const shown = scrubbing ?? Math.min(positionMs, durationMs);

  function commit(): void {
    if (scrubbing === null) return;
    onSeek(scrubbing);
    perform('player-ui.seek.set');
    setScrubbing(null);
  }

  return (
    <div className="player-scrubber">
      <span className="muted result-line">{formatDuration(seconds(shown))}</span>
      <input
        type="range"
        className="player-slider"
        aria-label={strings.playback.scrubber.seek.label}
        aria-valuetext={strings.playback.scrubber.progress.label({
          position: formatDuration(seconds(shown)),
          duration: formatDuration(seconds(durationMs)),
        })}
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
