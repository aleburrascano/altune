import { volumeLabel } from '@features/playback/core/volume';
import { usePerformAction } from '@shared/actions';
import { useRef } from 'react';

const VOLUME_STEP = 0.01;

interface VolumeSliderProps {
  volume: number;
  onVolume: (volume: number) => void;
  id?: string;
  label?: string;
}

export function VolumeSlider({ volume, onVolume, id, label }: VolumeSliderProps) {
  const perform = usePerformAction();
  const touched = useRef(false);

  function release(): void {
    if (!touched.current) return;
    touched.current = false;
    perform('rate-sleep-volume.volume.set');
  }

  return (
    <input
      id={id}
      type="range"
      className="slider"
      aria-label={label}
      min={0}
      max={1}
      step={VOLUME_STEP}
      value={volume}
      aria-valuetext={volumeLabel(volume)}
      onChange={(event) => {
        touched.current = true;
        onVolume(event.currentTarget.valueAsNumber);
      }}
      onPointerUp={release}
      onKeyUp={release}
      onBlur={release}
    />
  );
}
