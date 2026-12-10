import { useId } from 'react';
import { PLAYBACK_RATES, rateLabel } from '@features/playback/core/rate';
import { SLEEP_MINUTES, sleepSubtitle } from '@features/playback/core/sleepTimer';
import { volumeLabel } from '@features/playback/core/volume';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';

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
  const { sleepMinutesLeft } = snapshot;
  const subtitle = sleepSubtitle(sleepMinutesLeft);
  return (
    <fieldset className="player-options">
      <legend className="section-title">Player options</legend>
      <label htmlFor={`${id}-rate`}>Playback speed</label>
      <select
        id={`${id}-rate`}
        className="field"
        value={String(snapshot.rate)}
        onChange={(event) => {
          actions.setRate(Number(event.currentTarget.value));
        }}
      >
        {PLAYBACK_RATES.map((rate) => (
          <option key={rate} value={String(rate)}>
            {rateLabel(rate)}
          </option>
        ))}
      </select>
      <label htmlFor={`${id}-sleep`}>Sleep timer</label>
      <select
        id={`${id}-sleep`}
        className="field"
        value={sleepMinutesLeft === null ? SLEEP_OFF : 'running'}
        onChange={(event) => {
          const { value } = event.currentTarget;
          if (value === SLEEP_OFF) actions.cancelSleep();
          else actions.startSleep(Number(value));
        }}
      >
        <option value={SLEEP_OFF}>Off</option>
        {sleepMinutesLeft !== null && (
          <option value="running" disabled>
            {sleepMinutesLeft} min left
          </option>
        )}
        {SLEEP_MINUTES.map((minutes) => (
          <option key={minutes} value={String(minutes)}>
            {minutes} minutes
          </option>
        ))}
      </select>
      {subtitle !== null && (
        <p className="muted result-line" role="status">
          {subtitle}
        </p>
      )}
      <label htmlFor={`${id}-volume`}>Volume</label>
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
          actions.setVolume(event.currentTarget.valueAsNumber);
        }}
      />
    </fieldset>
  );
}
