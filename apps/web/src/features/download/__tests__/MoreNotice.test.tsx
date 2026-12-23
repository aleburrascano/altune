import { setup } from '@features/download/__tests__/renderedDock';
import type { ListedTrack } from '@features/download/core/lifecycle';
import { expectAccessible } from '@testing/axe';
import { fakeAcquisition } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  playlistRenamedFrameFactory,
} from '@testing/factories';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const ANY_LINE = /^Showing \d+ downloads/;
const [FIRST, ...LATER] = ['Song 1', 'Song 2', 'Song 3', 'Song 4'].map(
  (title, index): ListedTrack => ({
    trackId: `track-${String(index + 1)}`,
    phase: 'finding',
    names: { title, artist: 'Ada Artist' },
  }),
);
const THREE_SONGS = [FIRST, ...LATER.slice(0, -1)].filter((song) => song !== undefined);

async function openedList(hasMore: boolean) {
  const acquisition = fakeAcquisition();
  const songCount = THREE_SONGS.length + (hasMore ? 1 : 0);
  acquisition.lists.push({ tracks: THREE_SONGS, hasMore, total: songCount });
  const dock = setup(acquisition);
  await dock.receive(playlistRenamedFrameFactory.build());
  await dock.user.click(screen.getByRole('button', { name: 'See all' }));
  const list = screen.getByRole('dialog', { name: 'Downloads' });
  function rows(): number {
    return within(list).getAllByRole('listitem').length;
  }
  return { ...dock, acquisition, list, rows };
}

describe('the line that says there are more downloads than the list shows', () => {
  it('counts the rows that are there, and says when the rest come', async () => {
    const { list, rows } = await openedList(true);

    expect(rows()).toBe(THREE_SONGS.length);
    expect(
      within(list).getByText('Showing 3 downloads. The rest appear as these finish.'),
    ).toBeVisible();
  });

  it('counts a failed song too, because it has a row', async () => {
    const { list, rows, receive, acquisition } = await openedList(true);
    acquisition.lists.push({ tracks: LATER, hasMore: true, total: 4 });

    await receive(acquisitionFailedFrameFactory.build());

    expect(rows()).toBe(THREE_SONGS.length + 1);
    expect(
      within(list).getByText('Showing 4 downloads. The rest appear as these finish.'),
    ).toBeVisible();
  });

  it('leaves as soon as the list shows them all', async () => {
    const { list, receive, acquisition } = await openedList(true);
    acquisition.lists.push({ tracks: LATER, hasMore: false, total: 3 });

    await receive(acquisitionCompletedFrameFactory.build());

    expect(within(list).getByText('Song 4')).toBeVisible();
    expect(screen.queryByText(ANY_LINE)).not.toBeInTheDocument();
  });

  it('leaves when every song has a row, though the server lists only some of them', async () => {
    const { list, receive, acquisition } = await openedList(true);
    acquisition.lists.push({ tracks: LATER.slice(1), hasMore: true, total: 3 });

    await receive(acquisitionFailedFrameFactory.build());

    expect(within(list).getByText('Song 4')).toBeVisible();
    expect(screen.queryByText(ANY_LINE)).not.toBeInTheDocument();
    expect(
      screen.getByRole('region', { name: 'Downloading 3 songs, 1 failed' }),
    ).toBeInTheDocument();
  });

  it('speaks of one download when the list shows one', async () => {
    const acquisition = fakeAcquisition();
    acquisition.lists.push({ tracks: LATER.slice(-1), hasMore: true, total: 2 });
    const { receive, user } = setup(acquisition);
    await receive(playlistRenamedFrameFactory.build());

    await user.click(screen.getByRole('button', { name: 'See all' }));

    expect(screen.getByText('Showing 1 download. The rest appear as it finishes.')).toBeVisible();
  });

  it('is not there when the list is whole', async () => {
    await openedList(false);

    expect(screen.queryByText(ANY_LINE)).not.toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Downloading 3 songs' })).toBeInTheDocument();
  });

  it('is read once, before the songs, and no live region repeats it', async () => {
    const { list } = await openedList(true);

    const line = within(list).getByText(ANY_LINE);

    expect(line.closest('[role="status"], [role="alert"], [aria-live]')).toBeNull();
    expect(line.compareDocumentPosition(within(list).getByRole('list'))).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
  });

  it('a11y: the list with the line has no axe violations', async () => {
    await openedList(true);
    expect(screen.getByText(ANY_LINE)).toBeVisible();

    await expectAccessible();
  });
});

describe('the count of the card, the strip and the spoken summary', () => {
  it('does not claim to be the total while there are more', async () => {
    await openedList(true);

    expect(screen.getByRole('region', { name: 'Downloading 3+ songs' })).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Downloading 3+ songs. Finding source…');
  });

  it('is the same on the strip', async () => {
    const acquisition = fakeAcquisition();
    acquisition.lists.push({ tracks: THREE_SONGS, hasMore: true, total: 4 });
    const { receive } = setup(acquisition, 'strip');

    await receive(playlistRenamedFrameFactory.build());

    const name = 'Downloading 3+ songs. Finding source… Open the downloads list.';
    const strip = screen.getByRole('button', { name });
    expect(within(strip).getByText('Downloading 3+ songs')).toBeVisible();
  });
});
