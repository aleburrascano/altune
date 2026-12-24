import { setup } from '@features/download/__tests__/renderedDock';
import type { RetryOutcome } from '@features/download/core/retry';
import { expectAccessible } from '@testing/axe';
import type { WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition } from '@testing/downloadFakes';
import { acquisitionFailedFrameFactory, acquisitionStartedFrameFactory } from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { act, fireEvent, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const ALL_SONGS = 200;
const MOST_DRAWN = 50;
const NEXT = 2;
const MIDDLE = 100;
const LAST = 180;
const FAR_DOWN_PX = 4_800;
const LONG_LIST_SCAN_LIMIT_MS = 30_000;

function trackId(n: number): string {
  return `track-${String(n)}`;
}

function started(n: number): WireFrame {
  return acquisitionStartedFrameFactory.build({
    id: `evt-started-${String(n)}`,
    data: { track_id: trackId(n), title: `Song ${String(n)}`, artist: 'Ada Artist' },
  });
}

function failed(n: number): WireFrame {
  return acquisitionFailedFrameFactory.build({
    id: `evt-failed-${String(n)}`,
    data: { track_id: trackId(n), reason: 'no_match_found' },
  });
}

async function longList(failures: readonly number[], retry = fakeAcquisition()) {
  const harness = setup(retry);
  await harness.receive(
    ...Array.from({ length: ALL_SONGS }, (_, n) => started(n)),
    ...failures.map(failed),
  );
  await harness.user.click(screen.getByRole('button', { name: 'See all' }));
  const list = screen.getByRole('dialog', { name: 'Downloads' });
  return {
    ...harness,
    list,
    button: (name: string) => within(list).getByRole('button', { name }),
    row: (title: string) => within(list).getByText(title).closest('li'),
    scrollAway: () => {
      within(list).getByRole('list').getBoundingClientRect = () => new DOMRect(0, -FAR_DOWN_PX);
      fireEvent.scroll(list);
    },
  };
}

describe('two hundred downloads in the open list', () => {
  it('draws only the songs near the screen, and says how many there are', async () => {
    const { list, row } = await longList([]);

    expect(within(list).getAllByRole('listitem').length).toBeLessThan(MOST_DRAWN);
    expect(row('Song 1')).toHaveAttribute('aria-posinset', '2');
    expect(row('Song 1')).toHaveAttribute('aria-setsize', '200');
  });

  it('lets Tab and Shift+Tab reach the buttons of every failed song', async () => {
    const { user } = await longList([1, MIDDLE, LAST]);
    const wanted = [
      'Retry downloading Song 1',
      'Dismiss Song 1',
      'Retry downloading Song 100',
      'Dismiss Song 100',
      'Retry downloading Song 180',
      'Dismiss Song 180',
    ];

    for (const name of wanted) {
      await user.tab();
      expect(document.activeElement).toHaveAccessibleName(name);
    }
    for (const name of [...wanted].reverse().slice(1)) {
      await user.tab({ shift: true });
      expect(document.activeElement).toHaveAccessibleName(name);
    }
  });

  it('keeps the focus on a song that scrolled away, and Dismiss gives it to the next song', async () => {
    const { user, button, row, scrollAway } = await longList([1]);
    act(() => {
      button('Dismiss Song 1').focus();
    });

    scrollAway();
    expect(button('Dismiss Song 1')).toHaveFocus();
    await user.keyboard('{Enter}');

    expect(row('Song 2')).toHaveFocus();
  });

  it('brings the next song into view only once the dismissed one is gone', async () => {
    const { user, button, row, list, scrollAway } = await longList([1]);
    act(() => {
      button('Dismiss Song 1').focus();
    });
    scrollAway();
    const next = row('Song 2');
    const songsWhenShown: (string | null)[] = [];
    if (next !== null) {
      next.scrollIntoView = () => {
        songsWhenShown.push(within(list).queryByText('Song 1')?.textContent ?? null);
      };
    }

    await user.keyboard('{Enter}');

    expect(songsWhenShown).toEqual([null]);
  });

  it('gives the focus to the list when the next song leaves too, and more are not drawn', async () => {
    const { button, list, scrollAway } = await longList([1, NEXT]);
    act(() => {
      button('Dismiss Song 1').focus();
    });
    scrollAway();

    fireEvent.click(button('Clear failed'));

    expect(list).toHaveFocus();
  });

  it('announces a refusal of a song that scrolled away', async () => {
    const answer = deferred<RetryOutcome>();
    const { user, button, scrollAway } = await longList([1], fakeAcquisition(answer.promise));
    await user.click(button('Retry downloading Song 1'));
    act(() => {
      button('Close').focus();
    });
    scrollAway();

    await act(async () => {
      answer.resolve({ kind: 'refused', refusal: 'paused' });
      await flushPromises();
    });

    expect(screen.getByRole('alert')).toHaveTextContent('Downloads are paused right now.');
  });

  it(
    'a11y: the middle of the list has no axe violations',
    async () => {
      const { scrollAway } = await longList([1, MIDDLE, LAST]);
      scrollAway();

      await expectAccessible();
    },
    LONG_LIST_SCAN_LIMIT_MS,
  );
});
