import {
  actionsOf,
  openOptions,
  PLAYING,
  recording,
} from '@features/playback/__tests__/nowPlayingHarness';
import { expectAccessible } from '@testing/axe';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { fireEvent, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const FAST = 1.5;
const FIFTEEN = 15;
const QUARTER_VOLUME = 0.25;
const MID_DRAG = 0.4;
const LOUDER = 0.6;

describe('player options', () => {
  it('a11y: the player options dialog has no axe violations', async () => {
    await openOptions(recording({ ...PLAYING, sleepMinutesLeft: FIFTEEN }).player);

    await expectAccessible();
  });

  it('[rate-sleep-volume.rate.set] picks a playback speed', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = await openOptions(player, recorded);

    expect(screen.getByRole('combobox', { name: 'Playback speed' })).toHaveValue('1');
    await user.selectOptions(screen.getByRole('combobox', { name: 'Playback speed' }), '1.5×');

    expect(calls).toEqual([`rate ${String(FAST)}`]);
    expect(actionsOf(recorded).at(-1)).toBe('rate-sleep-volume.rate.set');
  });

  it('shows the speed in use', async () => {
    await openOptions(recording({ ...PLAYING, rate: FAST }).player);

    expect(screen.getByRole('combobox', { name: 'Playback speed' })).toHaveValue(String(FAST));
  });

  it('[rate-sleep-volume.sleep.set] starts and turns off the sleep timer', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = await openOptions(player, recorded);

    expect(screen.getByRole('combobox', { name: 'Sleep timer' })).toHaveValue('off');
    await user.selectOptions(screen.getByRole('combobox', { name: 'Sleep timer' }), '15 minutes');

    expect(calls).toEqual(['sleep 15']);
    expect(actionsOf(recorded).at(-1)).toBe('rate-sleep-volume.sleep.set');
  });

  it('shows the time left and can turn the timer off', async () => {
    const { player, calls } = recording({ ...PLAYING, sleepMinutesLeft: FIFTEEN });
    const user = await openOptions(player);

    expect(screen.getByText('Pausing in 15 min')).toBeVisible();
    await user.selectOptions(screen.getByRole('combobox', { name: 'Sleep timer' }), 'Off');

    expect(calls).toEqual(['sleep off']);
  });

  it('[rate-sleep-volume.volume.set] changes the volume, says it as a percentage and records once on release', async () => {
    const { player, calls } = recording({ ...PLAYING, volume: QUARTER_VOLUME });
    const recorded = recordingTelemetry();
    await openOptions(player, recorded);
    const slider = within(screen.getByRole('dialog')).getByRole('slider', { name: 'Volume' });
    const before = actionsOf(recorded).length;

    expect(slider).toHaveAttribute('aria-valuetext', '25%');
    fireEvent.change(slider, { target: { value: String(MID_DRAG) } });
    fireEvent.change(slider, { target: { value: String(LOUDER) } });
    expect(actionsOf(recorded)).toHaveLength(before);
    fireEvent.pointerUp(slider);
    fireEvent.blur(slider);

    expect(calls).toEqual([`volume ${String(MID_DRAG)}`, `volume ${String(LOUDER)}`]);
    expect(actionsOf(recorded).slice(before)).toEqual(['rate-sleep-volume.volume.set']);
  });

  it('[rate-sleep-volume.sheet.close] closes the options dialog with its button', async () => {
    const recorded = recordingTelemetry();
    const user = await openOptions(recording(PLAYING).player, recorded);

    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Close' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(actionsOf(recorded).at(-1)).toBe('rate-sleep-volume.sheet.close');
  });
});
