import { PLAYBACK_RATES, rateLabel } from '@features/playback/core/rate';
import { SLEEP_MINUTES, sleepSubtitle } from '@features/playback/core/sleepTimer';
import { volumeLabel } from '@features/playback/core/volume';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { useId, useRef } from 'react';

export type PlayerOptionsActions = Pick<
  Player,
  'setRate' | 'setVolume' | 'startSleep' | 'cancelSleep'
>;

interface PlayerOptionsProps {
  snapshot: PlayerSnapshot;
  actions: PlayerOptionsActions;
}

const SLEEP_OFF = 'off';
const VOLUME_STEP = 0.01;

export function PlayerOptions({ snapshot, actions }: PlayerOptionsProps) {
  const id = useId();
  const perform = usePerformAction();
  const touched = useRef(false);
  const { sleepMinutesLeft } = snapshot;

  function release(): void {
    if (!touched.current) return;
    touched.current = false;
    perform('rate-sleep-volume.volume.set');
  }

  const subtitle = sleepSubtitle(sleepMinutesLeft);
  return (
    <fieldset className="player-options">
      <legend className="section-title">{strings.playback.options.title}</legend>
      <label htmlFor={`${id}-rate`}>{strings.playback.rate.title}</label>
      <select
        id={`${id}-rate`}
        className="field"
        value={String(snapshot.rate)}
        onChange={(event) => {
          perform('rate-sleep-volume.rate.set');
          actions.setRate(Number(event.currentTarget.value));
        }}
      >
        {PLAYBACK_RATES.map((rate) => (
          <option key={rate} value={String(rate)}>
            {rateLabel(rate)}
          </option>
        ))}
      </select>
      <label htmlFor={`${id}-sleep`}>{strings.playback.sleep.title}</label>
      <select
        id={`${id}-sleep`}
        className="field"
        value={sleepMinutesLeft === null ? SLEEP_OFF : 'running'}
        onChange={(event) => {
          const { value } = event.currentTarget;
          perform('rate-sleep-volume.sleep.set');
          if (value === SLEEP_OFF) actions.cancelSleep();
          else actions.startSleep(Number(value));
        }}
      >
        <option value={SLEEP_OFF}>{strings.playback.sleep.off.action}</option>
        {sleepMinutesLeft !== null && (
          <option value="running" disabled>
            {strings.playback.sleep.left.status({ minutes: sleepMinutesLeft })}
          </option>
        )}
        {SLEEP_MINUTES.map((minutes) => (
          <option key={minutes} value={String(minutes)}>
            {strings.playback.sleep.duration.title({ minutes })}
          </option>
        ))}
      </select>
      {subtitle !== null && (
        <p className="muted result-line" role="status">
          {subtitle}
        </p>
      )}
      <label htmlFor={`${id}-volume`}>{strings.playback.volume.title}</label>
      <input
        id={`${id}-volume`}
        type="range"
        className="player-slider"
        min={0}
        max={1}
        step={VOLUME_STEP}
        value={snapshot.volume}
        aria-valuetext={volumeLabel(snapshot.volume)}
        onChange={(event) => {
          touched.current = true;
          actions.setVolume(event.currentTarget.valueAsNumber);
        }}
        onPointerUp={release}
        onKeyUp={release}
        onBlur={release}
      />
    </fieldset>
  );
}
