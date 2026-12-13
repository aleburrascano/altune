import type { Lyrics, LyricsPort } from '@features/playback';
import {
  actionsOf,
  openLyrics,
  PLAYING,
  recording,
} from '@features/playback/__tests__/nowPlayingHarness';
import { expectAccessible } from '@testing/axe';
import { fakeLyricsPort, NO_LYRICS } from '@testing/fakePlayer';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const SYNCED: Lyrics = {
  plain: 'one\ntwo\nthree',
  syncedLines: [
    { line: 'one', milliseconds: 1000, durationMs: 0 },
    { line: 'two', milliseconds: 4000, durationMs: 0 },
    { line: '', milliseconds: 9000, durationMs: 0 },
  ],
  writers: ['Ada Writer', 'Bo Writer'],
  copyright: '(c) Example Music',
  degraded: false,
};

const PLAIN: Lyrics = { ...NO_LYRICS, plain: '  la la la\nlo lo  ' };
const LYRIC_LINE_NAME = /^(one|two|Instrumental)$/;
const PLAIN_LYRIC_TEXT = /la la la/;
const DURING_SECOND_LINE_MS = 4500;

describe('lyrics', () => {
  it('a11y: the synced lyrics have no axe violations', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort(SYNCED));
    await screen.findByRole('list', { name: 'Lyrics' });

    await expectAccessible();
  });

  it('shows the synced lines, marks the one being sung and the credits', async () => {
    await openLyrics(
      recording({ ...PLAYING, positionMs: DURING_SECOND_LINE_MS }).player,
      fakeLyricsPort(SYNCED),
    );

    const lines = await screen.findAllByRole('button', { name: LYRIC_LINE_NAME });
    expect(lines.map((line) => line.getAttribute('aria-current'))).toEqual([null, 'true', null]);
    expect(within(lines[2] ?? document.body).getByText('♪')).toBeVisible();
    expect(screen.getByText('Written by Ada Writer, Bo Writer')).toBeVisible();
    expect(screen.getByText('(c) Example Music')).toBeVisible();
  });

  it('says quietly that the lyrics source failed when the server marked them degraded', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort({ ...SYNCED, degraded: true }));

    expect(
      await screen.findByText(
        'The lyrics source had a problem, so these lyrics may be incomplete.',
      ),
    ).toBeVisible();
  });

  it('marks a line only for its duration, so no line is marked in the gap before the next', async () => {
    const timed: Lyrics = {
      ...SYNCED,
      syncedLines: [
        { line: 'one', milliseconds: 1000, durationMs: 2000 },
        { line: 'two', milliseconds: 4000, durationMs: 0 },
      ],
    };
    await openLyrics(recording({ ...PLAYING, positionMs: 3500 }).player, fakeLyricsPort(timed));

    const lines = await screen.findAllByRole('button', { name: LYRIC_LINE_NAME });
    expect(lines.map((line) => line.getAttribute('aria-current'))).toEqual([null, null]);
  });

  it('[player-ui.lyrics.seek-line] seeks to a line when it is pressed', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = await openLyrics(player, fakeLyricsPort(SYNCED), recorded);

    await user.click(await screen.findByRole('button', { name: 'two' }));

    expect(calls).toEqual(['seek 4000']);
    expect(actionsOf(recorded).at(-1)).toBe('player-ui.lyrics.seek-line');
  });

  it('shows plain lyrics when there are no synced lines', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort(PLAIN));

    expect(await screen.findByText(PLAIN_LYRIC_TEXT)).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Lyrics' })).not.toBeInTheDocument();
  });

  it('says so when the track has no lyrics', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort());

    expect(await screen.findByText('No lyrics for this song.')).toBeVisible();
  });

  it('shows a loading state while the lyrics are on their way', async () => {
    const never: LyricsPort = { get: () => new Promise(() => undefined) };
    await openLyrics(recording(PLAYING).player, never);

    expect(await screen.findByRole('status', { name: 'Loading lyrics' })).toBeVisible();
  });

  it('[player-ui.lyrics.retry] says it could not load them and tries again on request', async () => {
    let attempts = 0;
    const flaky: LyricsPort = {
      get: () => {
        attempts += 1;
        return attempts === 1 ? Promise.reject(new Error('down')) : Promise.resolve(SYNCED);
      },
    };
    const recorded = recordingTelemetry();
    const user = await openLyrics(recording(PLAYING).player, flaky, recorded);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load lyrics.");
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('button', { name: 'one' })).toBeVisible();
    expect(actionsOf(recorded).at(-1)).toBe('player-ui.lyrics.retry');
  });

  it('asks for the lyrics of the track that is playing', async () => {
    const asked: string[] = [];
    const port: LyricsPort = {
      get: (request) => {
        asked.push(`${request.title} / ${request.artist}`);
        return Promise.resolve(NO_LYRICS);
      },
    };
    await openLyrics(recording(PLAYING).player, port);

    await screen.findByText('No lyrics for this song.');
    expect(asked).toEqual(['Title a / Ada Artist']);
  });
});
