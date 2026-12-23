import { setup } from '@features/download/__tests__/renderedDock';
import type { RetryOutcome } from '@features/download/core/retry';
import { expectAccessible } from '@testing/axe';
import type { RetryAnswer, WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition } from '@testing/downloadFakes';
import {
  acquisitionFailedFrameFactory,
  acquisitionStartedFrameFactory,
  replaceFailedFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { performedActions } from '@testing/telemetryFakes';
import { act, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const MINUTE_MS = 60_000;
const ANY_DISMISS = /^Dismiss/;
const ANY_RETRY = /^Retry/;
const CLEAR = 'Clear failed';
const PLACES = ['card', 'list'] as const;

type Place = (typeof PLACES)[number];

function started(title: string): WireFrame {
  return acquisitionStartedFrameFactory.build({
    id: `evt-started-${title}`,
    data: { track_id: title, title, artist: 'Ada Artist' },
  });
}

function failed(title: string): WireFrame {
  return acquisitionFailedFrameFactory.build({
    id: `evt-failed-${title}`,
    data: { track_id: title, reason: 'no_match_found' },
  });
}

interface Songs {
  readonly failures?: readonly string[];
  readonly running?: readonly string[];
  readonly retry?: RetryAnswer;
}

async function shown(
  place: Place,
  { failures = [], running = [], retry = { kind: 'started' } }: Songs,
) {
  const harness = setup(fakeAcquisition(retry));
  await harness.receive(...[...failures, ...running].map(started), ...failures.map(failed));
  if (place === 'list') await harness.user.click(screen.getByRole('button', { name: 'See all' }));
  const home = screen.getByRole(place === 'list' ? 'dialog' : 'region');
  function button(name: string): HTMLElement {
    return within(home).getByRole('button', { name });
  }
  function row(title: string): HTMLElement | undefined {
    return within(home)
      .getAllByRole('listitem')
      .find((item) => within(item).queryByText(title, { exact: false }) !== null);
  }
  function titles(): (string | undefined)[] {
    const wanted = [...failures, ...running];
    return within(home)
      .queryAllByRole('listitem')
      .map((item) => wanted.find((title) => within(item).queryByText(title, { exact: false })));
  }
  return { ...harness, home, button, row, titles };
}

describe('a failed song in the list of downloads', () => {
  it.each(PLACES)('is still in the %s after a minute, with its reason and Retry', async (place) => {
    const { clock, button, titles } = await shown(place, { failures: ['Morning'] });

    act(() => {
      clock.advance(MINUTE_MS);
    });

    expect(titles()).toEqual(['Morning']);
    expect(button('Retry downloading Morning')).toBeVisible();
    expect(button('Dismiss Morning')).toBeVisible();
  });

  it('keeps the strip of a phone in place, which says "1 failed"', async () => {
    const { clock, receive } = setup(fakeAcquisition(), 'strip');
    await receive(started('Morning'), failed('Morning'));

    act(() => {
      clock.advance(MINUTE_MS);
    });

    expect(screen.getByRole('button')).toHaveAccessibleName('1 failed. Open the downloads list.');
  });

  it('[acquisition.track.dismiss] leaves the card when it is dismissed there', async () => {
    const { user, recorded, button, titles } = await shown('card', {
      failures: ['Morning', 'Noon'],
    });

    await user.click(button('Dismiss Noon'));

    expect(titles()).toEqual(['Morning']);
    expect(performedActions(recorded).at(-1)).toEqual({ action: 'acquisition.track.dismiss' });
  });

  it('can be dismissed when only its replace failed, which offers no Retry', async () => {
    const { receive, user } = setup();
    await receive(
      acquisitionStartedFrameFactory.build(),
      replaceFailedFrameFactory.build({ data: { track_id: 'track-1', reason: 'storage_failed' } }),
    );
    expect(screen.queryByRole('button', { name: ANY_RETRY })).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Dismiss First Light' }));

    expect(screen.queryByRole('region')).not.toBeInTheDocument();
  });

  it('can be dismissed when the server sent no title for it', async () => {
    const { receive, user } = setup();
    await receive(acquisitionFailedFrameFactory.build());

    await user.click(screen.getByRole('button', { name: 'Dismiss this song' }));

    expect(screen.queryByRole('region')).not.toBeInTheDocument();
  });

  it('can be dismissed while its retry waits, and the late answer does not bring it back', async () => {
    const answer = deferred<RetryOutcome>();
    const { user, button } = await shown('card', { failures: ['Morning'], retry: answer.promise });
    await user.click(button('Retry downloading Morning'));
    expect(button('Retry downloading Morning')).toHaveTextContent('Retrying…');

    await user.click(button('Dismiss Morning'));
    await act(async () => {
      answer.resolve({ kind: 'refused', refusal: 'paused' });
      await flushPromises();
    });

    expect(screen.queryByRole('region')).not.toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('offers no Dismiss while it runs', async () => {
    const { home } = await shown('list', { running: ['Evening'] });

    expect(within(home).queryByRole('button', { name: ANY_DISMISS })).not.toBeInTheDocument();
  });

  it('a11y: three failed songs in the card and the list have no axe violations', async () => {
    const { button } = await shown('list', { failures: ['Morning', 'Noon', 'Night'] });
    expect(button(CLEAR)).toBeVisible();

    await expectAccessible();
  });
});

describe('the keyboard focus after a Dismiss', () => {
  it.each(PLACES)('goes to the next song of the %s, whether it failed or runs', async (place) => {
    const { user, button, row } = await shown(place, {
      failures: ['Morning', 'Noon'],
      running: ['Evening'],
    });
    act(() => {
      button('Dismiss Morning').focus();
    });

    await user.keyboard('{Enter}');
    expect(row('Noon')).toHaveFocus();
    act(() => {
      button('Dismiss Noon').focus();
    });
    await user.keyboard(' ');

    expect(row('Evening')).toHaveFocus();
  });

  it.each(PLACES)('goes to the %s itself after its last song', async (place) => {
    const { user, home, button, titles } = await shown(place, { failures: ['Morning', 'Noon'] });
    act(() => {
      button('Dismiss Noon').focus();
    });

    await user.keyboard('{Enter}');

    expect(titles()).toEqual(['Morning']);
    expect(home).toHaveFocus();
  });

  it.each(PLACES)('goes to a place that stays when the %s closes with it', async (place) => {
    const { user, button } = await shown(place, { failures: ['Morning'] });
    act(() => {
      button('Dismiss Morning').focus();
    });

    await user.keyboard('{Enter}');

    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(document.body).not.toHaveFocus();
  });

  it('stays in the list when the song starts again under it', async () => {
    const { receive, home, button } = await shown('list', { failures: ['Morning'] });
    act(() => {
      button('Dismiss Morning').focus();
    });

    await receive(started('Morning'));

    expect(within(home).queryByRole('button', { name: ANY_DISMISS })).not.toBeInTheDocument();
    expect(home).toHaveFocus();
  });
});

describe('clearing every failed song at once', () => {
  it('is offered from two failed songs up', async () => {
    const { user, home, button } = await shown('list', {
      failures: ['Morning', 'Noon'],
      running: ['Evening'],
    });
    expect(button(CLEAR)).toBeVisible();

    await user.click(button('Dismiss Morning'));

    expect(within(home).queryByRole('button', { name: CLEAR })).not.toBeInTheDocument();
  });

  it('[acquisition.list.clear-failed] leaves the running song, and the focus in the list', async () => {
    const { user, recorded, home, button, titles } = await shown('list', {
      failures: ['Morning', 'Noon'],
      running: ['Evening'],
    });

    await user.click(button(CLEAR));

    expect(titles()).toEqual(['Evening']);
    expect(performedActions(recorded).at(-1)).toEqual({ action: 'acquisition.list.clear-failed' });
    expect(home).toHaveFocus();
  });

  it('closes the list when nothing else is in it', async () => {
    const { user, button } = await shown('list', { failures: ['Morning', 'Noon'] });

    await user.click(button(CLEAR));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByRole('region')).not.toBeInTheDocument();
    expect(document.body).not.toHaveFocus();
  });
});
