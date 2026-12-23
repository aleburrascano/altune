import { setup } from '@features/download/__tests__/renderedDock';
import type { RetryOutcome } from '@features/download/core/retry';
import type { WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition } from '@testing/downloadFakes';
import { acquisitionFailedFrameFactory, acquisitionStartedFrameFactory } from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { act, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const GONE_WORDS = 'This song is no longer in your library. Save it again to get it.';
const RETRY = 'Retry downloading Morning';
const DISMISS = 'Dismiss Morning';
const PLACES = ['card', 'list'] as const;

type Place = (typeof PLACES)[number];

function started(id: string): WireFrame {
  return acquisitionStartedFrameFactory.build({
    id,
    data: { track_id: 'morning', title: 'Morning', artist: 'Ada Artist' },
  });
}

function failed(id: string): WireFrame {
  return acquisitionFailedFrameFactory.build({
    id,
    data: { track_id: 'morning', reason: 'no_match_found' },
  });
}

async function retriedGoneSong(place: Place) {
  const harness = setup(fakeAcquisition({ kind: 'refused', refusal: 'not-found' }));
  const { user, receive } = harness;
  await receive(started('evt-1'), failed('evt-2'));
  if (place === 'list') await user.click(screen.getByRole('button', { name: 'See all' }));
  const home = screen.getByRole(place === 'list' ? 'dialog' : 'region');
  act(() => {
    within(home).getByRole('button', { name: RETRY }).focus();
  });
  await user.keyboard('{Enter}');
  return { ...harness, home };
}

describe.each(PLACES)('a retry of a song that is no longer in the library, in the %s', (place) => {
  it('says to save the song again, and offers Dismiss but no Retry', async () => {
    const { home } = await retriedGoneSong(place);

    expect(within(home).queryByRole('button', { name: RETRY })).not.toBeInTheDocument();
    expect(within(home).getByRole('button', { name: DISMISS })).toBeVisible();
    expect(within(home).getByText(GONE_WORDS, { selector: '.alert' })).toBeVisible();
  });

  it('keeps the keyboard focus on the song, not on its Dismiss button', async () => {
    const { home } = await retriedGoneSong(place);

    expect(within(home).getByRole('listitem')).toHaveFocus();
  });

  it('offers Retry again once the song has failed again', async () => {
    const { home, receive } = await retriedGoneSong(place);
    expect(within(home).queryByRole('button', { name: RETRY })).not.toBeInTheDocument();

    await receive(failed('evt-3'));

    expect(within(home).getByRole('button', { name: RETRY })).toBeVisible();
    expect(within(home).queryByText(GONE_WORDS)).not.toBeInTheDocument();
  });
});

it('a song that is gone comes into view only once its Retry is gone', async () => {
  const answer = deferred<RetryOutcome>();
  const { user, receive } = setup(fakeAcquisition(answer.promise));
  await receive(started('evt-1'), failed('evt-2'));
  await user.click(screen.getByRole('button', { name: 'See all' }));
  const list = screen.getByRole('dialog');
  const row = within(list).getByRole('listitem');
  await user.click(within(list).getByRole('button', { name: RETRY }));
  const retriesWhenShown: number[] = [];
  row.scrollIntoView = () => {
    retriesWhenShown.push(within(list).queryAllByRole('button', { name: RETRY }).length);
  };

  await act(async () => {
    answer.resolve({ kind: 'refused', refusal: 'not-found' });
    await flushPromises();
  });

  expect(retriesWhenShown).toEqual([0]);
  expect(row).toHaveFocus();
});
