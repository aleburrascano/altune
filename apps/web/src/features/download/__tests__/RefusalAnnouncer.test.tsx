import { setup } from '@features/download/__tests__/renderedDock';
import type { RetryOutcome } from '@features/download/core/retry';
import { fakeAcquisition } from '@testing/downloadFakes';
import { acquisitionFailedFrameFactory, acquisitionStartedFrameFactory } from '@testing/factories';
import { act, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const RETRY_NAME = /^Retry/;
const ANY_WAIT = /Retry in/;
const THREE_SECONDS_MS = 3_000;
const SECOND_MS = 1_000;
const READY_WORDS = 'You can retry now.';
const OVER_WORDS = 'This song was tried a moment ago. You can retry now.';
const PAUSED: RetryOutcome = { kind: 'refused', refusal: 'paused' };
const PAUSED_WORDS = 'Downloads are paused right now. Retry later.';
const WAIT: RetryOutcome = {
  kind: 'refused',
  refusal: { kind: 'cooling-down', waitMs: THREE_SECONDS_MS },
};

function waitWords(wait: string): string {
  return `This song was tried a moment ago. Retry in ${wait}.`;
}

async function failed(...outcomes: readonly RetryOutcome[]) {
  const harness = setup(fakeAcquisition(...outcomes));
  await harness.receive(
    acquisitionStartedFrameFactory.build(),
    acquisitionFailedFrameFactory.build(),
  );
  function pass(ms: number): void {
    act(() => {
      harness.clock.advance(ms);
    });
  }
  async function openList(): Promise<HTMLElement> {
    await harness.user.click(screen.getByRole('button', { name: 'See all' }));
    return screen.getByRole('dialog');
  }
  async function closeList(): Promise<void> {
    await harness.user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  }
  async function retryIn(place: HTMLElement): Promise<void> {
    await harness.user.click(within(place).getByRole('button', { name: RETRY_NAME }));
  }
  return { ...harness, card: screen.getByRole('region'), pass, openList, closeList, retryIn };
}

describe('a wait that the server asks for before the next retry', () => {
  it('counts down on the card and in the list, and then says that Retry is ready', async () => {
    const { card, pass, openList, retryIn } = await failed(WAIT);
    await retryIn(card);
    const list = await openList();

    for (const wait of ['3 seconds', '2 seconds', '1 second']) {
      expect(within(card).getByText(waitWords(wait))).toBeVisible();
      expect(within(list).getByText(waitWords(wait))).toBeVisible();
      pass(SECOND_MS);
    }

    expect(within(card).getByText(OVER_WORDS)).toBeVisible();
    expect(within(list).getByText(OVER_WORDS)).toBeVisible();
    expect(screen.queryByText(ANY_WAIT)).not.toBeInTheDocument();
  });

  it.each([
    ['before it is over', 0, waitWords('3 seconds')],
    ['once it is over', THREE_SECONDS_MS, OVER_WORDS],
  ])('takes another Retry %s', async (_when, ms, shown) => {
    const { card, retry, pass, retryIn } = await failed(WAIT, { kind: 'started' });
    await retryIn(card);
    pass(ms);
    expect(within(card).getByText(shown)).toBeVisible();

    await retryIn(card);

    expect(retry.asked).toEqual(['track-1', 'track-1']);
    expect(screen.queryByText(ANY_WAIT)).not.toBeInTheDocument();
  });
});

describe('what a screen reader hears of a refusal that names no wait', () => {
  it('is its words once, from one place, and not again when the list opens and closes', async () => {
    const { card, openList, closeList, retryIn } = await failed(PAUSED);

    await retryIn(card);
    expect(screen.getByRole('alert')).toHaveTextContent(PAUSED_WORDS);

    await openList();
    expect(screen.getByRole('alert')).toBeEmptyDOMElement();
    await closeList();
    expect(screen.getByRole('alert')).toBeEmptyDOMElement();
  });

  it('is said again when the next retry is refused in the same words', async () => {
    const { card, openList, retryIn } = await failed(PAUSED, PAUSED);
    await retryIn(card);
    const list = await openList();

    await retryIn(list);

    expect(within(list).getByRole('alert')).toHaveTextContent(PAUSED_WORDS);
    expect(screen.getAllByRole('alert')).toHaveLength(1);
  });
});

describe('what a screen reader hears of a wait', () => {
  it('is the wait once, no number while it counts, and then that Retry is ready', async () => {
    const { card, pass, retryIn } = await failed(WAIT);

    await retryIn(card);
    expect(screen.getByRole('alert')).toHaveTextContent(waitWords('3 seconds'));
    pass(SECOND_MS);
    expect(screen.getByRole('alert')).toBeEmptyDOMElement();
    pass(THREE_SECONDS_MS - SECOND_MS);

    expect(screen.getByRole('alert')).toHaveTextContent(READY_WORDS);
  });

  it('comes from inside the list while the list is open', async () => {
    const { pass, openList, retryIn } = await failed(WAIT);
    const list = await openList();

    await retryIn(list);
    expect(within(list).getByRole('alert')).toHaveTextContent(waitWords('3 seconds'));
    pass(THREE_SECONDS_MS);

    expect(within(list).getByRole('alert')).toHaveTextContent(READY_WORDS);
    expect(screen.getAllByRole('alert')).toHaveLength(1);
  });

  it.each([
    ['is new', 0, waitWords('3 seconds')],
    ['is over', THREE_SECONDS_MS, READY_WORDS],
  ])(
    'is not said again when the list opens and closes while the wait %s',
    async (_what, ms, words) => {
      const { card, pass, openList, closeList, retryIn } = await failed(WAIT);
      await retryIn(card);
      pass(ms);
      expect(screen.getByRole('alert')).toHaveTextContent(words);

      await openList();
      expect(screen.getByRole('alert')).toBeEmptyDOMElement();
      await closeList();

      expect(screen.getByRole('alert')).toBeEmptyDOMElement();
    },
  );

  it('is the wait of a second refusal too, in the same words, with the list still open', async () => {
    const { card, openList, retryIn } = await failed(WAIT, WAIT);
    await retryIn(card);
    const list = await openList();
    expect(within(list).getByRole('alert')).toBeEmptyDOMElement();

    await retryIn(list);

    expect(within(list).getByRole('alert')).toHaveTextContent(waitWords('3 seconds'));
  });
});
