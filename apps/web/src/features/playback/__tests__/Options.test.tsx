import { fireEvent, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { PLAYING, openNowPlaying, recording } from '@features/playback/__tests__/nowPlayingHarness';
import { expectAccessible } from '@testing/axe';

const FAST = 1.5;
const FIFTEEN = 15;
const QUARTER_VOLUME = 0.25;
const LOUDER = 0.6;

describe('player options', () => {
  it('a11y: the now-playing view with its options has no axe violations', async () => {
    await openNowPlaying(recording({ ...PLAYING, sleepMinutesLeft: FIFTEEN }).player);

    await expectAccessible();
  });

  it('picks a playback speed', async () => {
    const { player, calls } = recording(PLAYING);
    const user = await openNowPlaying(player);

    expect(screen.getByRole('combobox', { name: 'Playback speed' })).toHaveValue('1');
    await user.selectOptions(screen.getByRole('combobox', { name: 'Playback speed' }), '1.5×');

    expect(calls).toEqual([`rate ${String(FAST)}`]);
  });

  it('shows the speed in use', async () => {
    await openNowPlaying(recording({ ...PLAYING, rate: FAST }).player);

    expect(screen.getByRole('combobox', { name: 'Playback speed' })).toHaveValue(String(FAST));
  });

  it('starts and turns off the sleep timer', async () => {
    const { player, calls } = recording(PLAYING);
    const user = await openNowPlaying(player);

    expect(screen.getByRole('combobox', { name: 'Sleep timer' })).toHaveValue('off');
    await user.selectOptions(screen.getByRole('combobox', { name: 'Sleep timer' }), '15 minutes');

    expect(calls).toEqual(['sleep 15']);
  });

  it('shows the time left and can turn the timer off', async () => {
    const { player, calls } = recording({ ...PLAYING, sleepMinutesLeft: FIFTEEN });
    const user = await openNowPlaying(player);

    expect(screen.getByText('Pausing in 15 min')).toBeVisible();
    await user.selectOptions(screen.getByRole('combobox', { name: 'Sleep timer' }), 'Off');

    expect(calls).toEqual(['sleep off']);
  });

  it('changes the volume and says it as a percentage', async () => {
    const { player, calls } = recording({ ...PLAYING, volume: QUARTER_VOLUME });
    await openNowPlaying(player);
    const slider = screen.getByRole('slider', { name: 'Volume' });

    expect(slider).toHaveAttribute('aria-valuetext', '25%');
    fireEvent.change(slider, { target: { value: String(LOUDER) } });

    expect(calls).toEqual([`volume ${String(LOUDER)}`]);
  });
});
