import {
  createDownloadsService,
  createHttpAcquisitionPort,
  createHttpStreamOpener,
  DownloadsCard,
  DownloadsDock,
  DownloadsProvider,
  DownloadsStrip,
} from '@features/download';
import type { RetryOutcome } from '@features/download/core/retry';
import type { AcquisitionPort, StreamOpener } from '@features/download/ports/downloadPorts';
import { createApiClient } from '@shared/apiClient';
import { holdSaveRequested, TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expectAccessible } from '@testing/axe';
import type { FakeAcquisition, WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition, fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  replaceFailedFrameFactory,
  trackStatusFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { acceptedReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const STRIP_NAME = /First Light/;
const RETRY_NAME = /^Retry/;
const ONE_FAILED = /1 failed/;
const ANY_WAIT = /Retry in/;
const FIRST_LIGHT_HEADING = 'Downloading "First Light"';
const MAX_ROWS = 3;
const FOUR_SONGS = 4;
const SECOND_SONG = 2;
const OTHER_SONGS = 256;
const CARD_AND_LIST = 2;
const PAUSED_WORDS = 'Downloads are paused right now. Retry later.';
const OK = 200;
const DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;
const RETRY_REPLY_MS = 15_000;
const NOTICE_AFTER_MS = 3_000;

type Part = 'card' | 'strip';

interface ServerPorts {
  readonly opener: StreamOpener;
  readonly acquisition: AcquisitionPort;
}

function renderDock(ports: ServerPorts, part: Part) {
  const clock = fakeScheduler();
  const recorded = recordingTelemetry();
  const service = createDownloadsService({
    ...ports,
    scheduler: clock.scheduler,
    now: clock.now,
    telemetry: recorded.telemetry,
    log: { warn: () => undefined },
    random: () => 0,
    onLibraryChanged: () => undefined,
    onLibraryFrame: () => false,
  });
  const queries = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  const view = render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <QueryClientProvider client={queries}>
        <DownloadsProvider service={service}>
          <DownloadsDock>{part === 'card' ? <DownloadsCard /> : <DownloadsStrip />}</DownloadsDock>
        </DownloadsProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  return { clock, view, recorded, user: userEvent.setup() };
}

function setup(retry: FakeAcquisition = fakeAcquisition(), part: Part = 'card') {
  const wire = fakeOpener({ kind: 'live' });
  const dock = renderDock({ opener: wire.opener, acquisition: retry.port }, part);
  async function receive(...frames: readonly WireFrame[]): Promise<void> {
    await act(async () => {
      await flushPromises();
      wire.streams[0]?.push(frames.map(sseText).join(''));
      await flushPromises();
    });
  }
  return { ...dock, wire, receive, retry };
}

function serverStream() {
  const controllers: ReadableStreamDefaultController<Uint8Array>[] = [];
  const body = new ReadableStream<Uint8Array>({
    start: (controller) => {
      controllers.push(controller);
    },
  });
  async function send(frame: WireFrame): Promise<void> {
    await act(async () => {
      controllers[0]?.enqueue(new TextEncoder().encode(sseText(frame)));
      await flushPromises();
    });
  }
  return { reply: new Response(body, { status: OK }), send };
}

function overHttp(replies: readonly ScriptedReply[]) {
  const wire = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: 'https://altune.test' },
    {
      fetch: wire.fetch,
      accessToken: () => Promise.resolve('access-1'),
      newCorrelationId: () => 'corr-1',
    },
  );
  const ports = {
    opener: createHttpStreamOpener({
      client,
      log: { warn: () => undefined },
      now: () => 0,
    }),
    acquisition: createHttpAcquisitionPort({ client, log: { warn: () => undefined } }),
  };
  return { ports, requests: wire.requests };
}

describe('watching the downloads on the screen', () => {
  describe('saving a song and following its download to the end', () => {
    const REASON = 'storage_failed: disk full';

    it('shows the progress, why it failed, the retry and the finish, and reports the retry and both ends', async () => {
      const stream = serverStream();
      const failed = trackStatusFactory.build({
        acquisition_status: 'failed',
        failure_reason: REASON,
      });
      const { ports, requests } = overHttp([
        stream.reply,
        jsonReply(OK, failed),
        acceptedReply(),
        jsonReply(OK, trackStatusFactory.build()),
      ]);
      const { clock, user, recorded } = renderDock(ports, 'card');
      recorded.telemetry.record(holdSaveRequested(recorded.telemetry, 'track-1'));
      await act(flushPromises);

      await stream.send(acquisitionStartedFrameFactory.build());
      await stream.send(acquisitionProgressFrameFactory.build());
      const card = screen.getByRole('region', { name: FIRST_LIGHT_HEADING });
      expect(within(card).getByText('Downloading…')).toBeVisible();

      await stream.send(
        acquisitionFailedFrameFactory.build({ data: { track_id: 'track-1', reason: REASON } }),
      );
      await user.click(screen.getByRole('button', { name: 'See all' }));
      const list = screen.getByRole('dialog', { name: 'Downloads' });
      expect(within(list).getByText("Couldn't save this song. Try again.")).toBeVisible();

      await user.click(within(list).getByRole('button', { name: 'Retry downloading First Light' }));
      expect(await within(list).findByText('Finding source…')).toBeVisible();
      expect(
        within(list).queryByText("Couldn't save this song. Try again."),
      ).not.toBeInTheDocument();

      await stream.send(acquisitionCompletedFrameFactory.build());
      expect(within(list).getByText('Finishing up…')).toBeVisible();
      act(() => {
        clock.advance(DWELL_MS);
      });
      expect(within(list).getByText('Done')).toBeVisible();
      act(() => {
        clock.advance(DONE_HOLD_MS);
      });
      expect(screen.queryByText('First Light')).not.toBeInTheDocument();

      expect(requests.map(({ method, url }) => `${method ?? ''} ${url}`)).toEqual([
        'GET https://altune.test/v1/events',
        'GET https://altune.test/v1/tracks/track-1/status',
        'POST https://altune.test/v1/tracks/track-1/retry',
        'GET https://altune.test/v1/tracks/track-1/status',
      ]);
      const milestones = ['track_save_requested', 'retry_tapped', 'acquire_finished'];
      expect(recorded.events.filter((event) => milestones.includes(event.type))).toMatchObject([
        { type: 'track_save_requested' },
        { type: 'acquire_finished', payload: { failed: true, failure_reason: 'store_error' } },
        { type: 'retry_tapped' },
        { type: 'acquire_finished', payload: { failed: false, playable: true } },
      ]);
    });
  });

  function startedTrack(n: number): WireFrame {
    return acquisitionStartedFrameFactory.build({
      id: `evt-s${String(n)}`,
      data: { track_id: `track-${String(n)}`, title: `Song ${String(n)}`, artist: 'Ada Artist' },
    });
  }

  function completedTrack(n: number): WireFrame {
    return acquisitionCompletedFrameFactory.build({
      id: `evt-c${String(n)}`,
      data: { track_id: `track-${String(n)}`, audio_ref: `audio/${String(n)}.m4a` },
    });
  }

  const FAILED_TRACK = acquisitionFailedFrameFactory.build({
    data: { track_id: 'track-1', reason: 'download_failed' },
  });

  describe('the card', () => {
    it('a11y: the card with an in-flight and a failed download and its list have no axe violations', async () => {
      const { receive, user } = setup();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionStartedFrameFactory.build({
          id: 'evt-6',
          data: { track_id: 'track-2', title: 'Second Wind', artist: 'Ada Artist' },
        }),
        acquisitionFailedFrameFactory.build(),
      );
      await user.click(await screen.findByRole('button', { name: 'See all' }));
      await screen.findByRole('dialog', { name: 'Downloads' });

      await expectAccessible();
    });

    it('shows nothing while there are no downloads', async () => {
      setup();
      await act(flushPromises);

      expect(screen.queryByRole('region')).not.toBeInTheDocument();
      expect(screen.queryByRole('button')).not.toBeInTheDocument();
    });

    it('shows each song with its artist and its step under the summary heading', async () => {
      const { receive } = setup();

      await receive(acquisitionStartedFrameFactory.build());

      const card = screen.getByRole('region', { name: FIRST_LIGHT_HEADING });
      expect(within(card).getByText('First Light · Ada Artist')).toBeInTheDocument();
      expect(within(card).getByText('Finding source…')).toBeInTheDocument();
      await receive(acquisitionProgressFrameFactory.build());
      expect(within(card).getByText('Downloading…')).toBeInTheDocument();
    });

    it('says its step as it changes in a polite live region', async () => {
      const { receive } = setup();

      await receive(acquisitionStartedFrameFactory.build());
      expect(screen.getByRole('status')).toHaveTextContent(
        'Downloading "First Light". Finding source…',
      );
      await receive(acquisitionProgressFrameFactory.build());

      expect(screen.getByRole('status')).toHaveTextContent(
        'Downloading "First Light". Downloading…',
      );
    });

    it.each(['card', 'strip'] as const)(
      'says in the %s how many failed apart from the title, which can be cut off',
      async (part) => {
        const { receive } = setup(fakeAcquisition(), part);

        await receive(startedTrack(SECOND_SONG), acquisitionStartedFrameFactory.build());
        await receive(FAILED_TRACK);

        expect(screen.getByText('1 failed')).toBeVisible();
        expect(screen.getByText('Downloading "Song 2"')).toBeVisible();
      },
    );

    it('shows at most three rows', async () => {
      const { receive } = setup();

      await receive(...Array.from({ length: FOUR_SONGS }, (_, index) => startedTrack(index + 1)));

      const card = screen.getByRole('region', { name: 'Downloading 4 songs' });
      expect(within(card).getAllByRole('listitem')).toHaveLength(MAX_ROWS);
    });

    it('lists every download, also those the card has no room for', async () => {
      const { receive, user } = setup();
      await receive(...Array.from({ length: FOUR_SONGS }, (_, index) => startedTrack(index + 1)));

      await user.click(screen.getByRole('button', { name: 'See all' }));

      const dialog = screen.getByRole('dialog', { name: 'Downloads' });
      expect(within(dialog).getAllByRole('listitem')).toHaveLength(FOUR_SONGS);
    });

    it('leaves a finished song out of the card while another one runs', async () => {
      const { receive, clock } = setup();
      await receive(startedTrack(1), startedTrack(SECOND_SONG), completedTrack(1));
      act(() => {
        clock.advance(DWELL_MS);
      });

      const card = screen.getByRole('region', { name: 'Downloading "Song 2"' });
      expect(within(card).getAllByRole('listitem')).toHaveLength(1);
      expect(within(card).queryByText('Song 1 · Ada Artist')).not.toBeInTheDocument();
    });

    it('shows a finished song as done in the list', async () => {
      const { receive, clock, user } = setup();
      await receive(startedTrack(1), completedTrack(1));
      act(() => {
        clock.advance(DWELL_MS);
      });

      await user.click(screen.getByRole('button', { name: 'See all' }));

      const dialog = screen.getByRole('dialog', { name: 'Downloads' });
      expect(within(dialog).getByText('Song 1')).toBeInTheDocument();
      expect(within(dialog).getByText('Done')).toBeInTheDocument();
    });

    it('draws the mark of the step in a row of the list, and no cover', async () => {
      const { receive, user } = setup();
      await receive(startedTrack(1));

      await user.click(screen.getByRole('button', { name: 'See all' }));

      const row = within(screen.getByRole('dialog', { name: 'Downloads' })).getByRole('listitem');
      const mark = within(row).getByText('Finding source…').querySelector('svg');
      expect([...row.querySelectorAll('svg, img')]).toEqual([mark]);
    });

    it('names a song the server sent no title for', async () => {
      const { receive, user } = setup();
      await receive(acquisitionFailedFrameFactory.build());

      expect(screen.getByRole('button', { name: 'Retry downloading this song' })).toBeVisible();
      expect(screen.getByText('Song')).toBeInTheDocument();
      await user.click(screen.getByRole('button', { name: 'See all' }));

      const dialog = screen.getByRole('dialog', { name: 'Downloads' });
      expect(within(dialog).getByText('Song')).toBeInTheDocument();
    });

    it('closes the open list when the last download leaves, and keeps it closed for the next one', async () => {
      const { receive, clock, user } = setup();
      await receive(startedTrack(1), completedTrack(1));
      await user.click(screen.getByRole('button', { name: 'See all' }));

      act(() => {
        clock.advance(DWELL_MS);
        clock.advance(DONE_HOLD_MS);
      });
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      await receive(startedTrack(SECOND_SONG));

      expect(screen.getByRole('region', { name: 'Downloading "Song 2"' })).toBeInTheDocument();
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    it('[acquisition.list.open] opens the list with See all', async () => {
      const { receive, user } = setup();
      await receive(acquisitionStartedFrameFactory.build());

      await user.click(screen.getByRole('button', { name: 'See all' }));

      const dialog = screen.getByRole('dialog', { name: 'Downloads' });
      expect(within(dialog).getByText('First Light')).toBeInTheDocument();
      expect(within(dialog).getByText('Ada Artist')).toBeInTheDocument();
    });

    it.each([
      ['Tab', false],
      ['Shift+Tab', true],
    ])(
      'opens the list with the focus on the list itself, not on a button at its end, and %s goes on to Close',
      async (_key, shift) => {
        const { receive, user } = setup();
        await receive(acquisitionStartedFrameFactory.build());

        await user.click(screen.getByRole('button', { name: 'See all' }));
        const list = screen.getByRole('dialog', { name: 'Downloads' });
        expect(list).toHaveFocus();
        await user.tab({ shift });

        expect(within(list).getByRole('button', { name: 'Close' })).toHaveFocus();
      },
    );

    it('closes the list with Escape and gives the focus back to See all', async () => {
      const { receive, user } = setup();
      await receive(acquisitionStartedFrameFactory.build());
      const seeAll = screen.getByRole('button', { name: 'See all' });
      await user.click(seeAll);
      expect(screen.getByRole('dialog', { name: 'Downloads' })).toBeVisible();

      await user.keyboard('{Escape}');

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      expect(seeAll).toHaveFocus();
    });

    it('[acquisition.list.close] closes the list with its Close button and records it', async () => {
      const { receive, user, recorded } = setup();
      await receive(acquisitionStartedFrameFactory.build());
      await user.click(screen.getByRole('button', { name: 'See all' }));

      await user.click(
        within(screen.getByRole('dialog', { name: 'Downloads' })).getByRole('button', {
          name: 'Close',
        }),
      );

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      expect(performedActions(recorded)).toEqual([
        { action: 'acquisition.list.open' },
        { action: 'acquisition.list.close' },
      ]);
    });

    it('opens the list from the keyboard', async () => {
      const { receive, user } = setup();
      await receive(acquisitionStartedFrameFactory.build());

      await user.tab();
      await user.keyboard('{Enter}');

      expect(screen.getByRole('dialog', { name: 'Downloads' })).toBeInTheDocument();
    });

    it('is headed Done and names the song once every song has finished', async () => {
      const { receive, clock } = setup();
      await receive(startedTrack(1), completedTrack(1));

      act(() => {
        clock.advance(DWELL_MS);
      });

      const card = screen.getByRole('region', { name: 'Done' });
      const row = within(card).getByRole('listitem');
      expect(within(row).getByText('Song 1 · Ada Artist')).toBeVisible();
      expect(within(row).getByText('Done')).toBeVisible();
      expect(screen.getByRole('status')).toHaveTextContent('Done');
    });

    it('aborts the stream when the frame goes away', async () => {
      const { wire, receive, view } = setup();
      await receive(acquisitionStartedFrameFactory.build());

      view.unmount();

      expect(wire.requests[0]?.signal.aborted).toBe(true);
    });
  });

  describe('the strip on a phone', () => {
    it('a11y: the phone strip has no axe violations', async () => {
      const { receive } = setup(fakeAcquisition(), 'strip');
      await receive(acquisitionStartedFrameFactory.build());

      await expectAccessible();
    });

    it('ends the summary before the instruction to open the list', async () => {
      const { receive } = setup(fakeAcquisition(), 'strip');

      await receive(acquisitionStartedFrameFactory.build());

      expect(screen.getByRole('button', { name: STRIP_NAME })).toHaveAccessibleName(
        'Downloading "First Light". Finding source… Open the downloads list.',
      );
    });

    it.each([
      [
        'several songs',
        [startedTrack(1), startedTrack(SECOND_SONG)],
        'Downloading 2 songs. Finding source… Open the downloads list.',
      ],
      ['a finished song', [startedTrack(1), completedTrack(1)], 'Done. Open the downloads list.'],
      [
        'a failed song',
        [acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build()],
        '1 failed. Open the downloads list.',
      ],
    ])('says what happens for %s', async (_what, frames, name) => {
      const { receive, clock } = setup(fakeAcquisition(), 'strip');

      await receive(...frames);
      act(() => {
        clock.advance(DWELL_MS);
      });

      expect(screen.getByRole('button')).toHaveAccessibleName(name);
    });

    it.each<[string, readonly WireFrame[], string]>([
      ['a finished song', [startedTrack(1), completedTrack(1)], 'Done'],
      [
        'a running song beside a finished one',
        [startedTrack(1), completedTrack(1), startedTrack(SECOND_SONG)],
        'Finding source…',
      ],
      ['a failed song', [startedTrack(1), FAILED_TRACK], 'Failed'],
      [
        'a failed song beside a finished one',
        [startedTrack(1), FAILED_TRACK, startedTrack(SECOND_SONG), completedTrack(SECOND_SONG)],
        'Failed',
      ],
    ])('draws the same mark for %s as the list does', async (_what, frames, step) => {
      const { receive, clock, user } = setup(fakeAcquisition(), 'strip');
      await receive(...frames);
      act(() => {
        clock.advance(DWELL_MS);
      });
      const strip = screen.getByRole('button');

      await user.click(strip);

      const mark = within(screen.getByRole('dialog')).getByText(step).querySelector('svg');
      expect(mark).not.toBeNull();
      expect(strip.querySelector('svg')?.innerHTML).toBe(mark?.innerHTML);
    });

    it('says that live updates are interrupted, above the button', async () => {
      const { receive, clock, wire } = setup(fakeAcquisition(), 'strip');
      await receive(acquisitionStartedFrameFactory.build());
      wire.streams[0]?.end();
      await act(flushPromises);

      act(() => {
        clock.advance(NOTICE_AFTER_MS);
      });

      const notice = screen.getByText('Live download updates are interrupted. Reconnecting…');
      expect(notice).toBeVisible();
      expect(screen.getByRole('button').compareDocumentPosition(notice)).toBe(
        Node.DOCUMENT_POSITION_PRECEDING,
      );
    });

    it('shows nothing while there are no downloads', async () => {
      setup(fakeAcquisition(), 'strip');
      await act(flushPromises);

      expect(screen.queryByRole('button')).not.toBeInTheDocument();
    });

    it('[acquisition.list.open] opens the list from the strip', async () => {
      const { receive, user } = setup(fakeAcquisition(), 'strip');
      await receive(acquisitionStartedFrameFactory.build());

      await user.click(screen.getByRole('button', { name: STRIP_NAME }));

      expect(screen.getByRole('dialog', { name: 'Downloads' })).toBeInTheDocument();
    });
  });

  function focused(): HTMLElement | null {
    return document.activeElement instanceof HTMLElement ? document.activeElement : null;
  }

  describe('retrying a failed song', () => {
    const FAILED = acquisitionFailedFrameFactory.build();

    async function failedCard(retry: FakeAcquisition) {
      const harness = setup(retry);
      await harness.receive(acquisitionStartedFrameFactory.build(), FAILED);
      return harness;
    }

    it('offers Retry on a failed download only, with a Failed mark', async () => {
      const { receive } = setup();
      await receive(acquisitionStartedFrameFactory.build());
      expect(screen.queryByRole('button', { name: RETRY_NAME })).not.toBeInTheDocument();

      await receive(FAILED);

      expect(screen.getByRole('button', { name: 'Retry downloading First Light' })).toBeVisible();
      expect(screen.getByText('Failed')).toBeInTheDocument();
      expect(screen.getByRole('region', { name: ONE_FAILED })).toBeInTheDocument();
    });

    it('says in the card why the download failed, with the words of the list', async () => {
      const REASON_WORDS = "Couldn't save this song. Try again.";
      const { receive, user } = setup();
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionFailedFrameFactory.build({
          data: { track_id: 'track-1', reason: 'storage_failed: disk full' },
        }),
      );

      const card = screen.getByRole('region', { name: ONE_FAILED });
      expect(within(card).getByText(REASON_WORDS)).toBeVisible();
      await user.click(screen.getByRole('button', { name: 'See all' }));

      expect(within(screen.getByRole('dialog')).getByText(REASON_WORDS)).toBeVisible();
    });

    it('says why a retry was refused, and lets the person try again', async () => {
      const retry = fakeAcquisition({ kind: 'refused', refusal: 'paused' }, { kind: 'started' });
      const { user } = await failedCard(retry);
      const button = screen.getByRole('button', { name: 'Retry downloading First Light' });

      await user.click(button);
      expect(await screen.findByRole('alert')).toHaveTextContent(PAUSED_WORDS);
      await user.click(button);

      expect(retry.asked).toEqual(['track-1', 'track-1']);
    });

    it('says in the card why the retry was refused, in the place of why the download failed', async () => {
      const REASON_WORDS = "Couldn't find this song. Try another version of it.";
      const { user } = await failedCard(fakeAcquisition({ kind: 'refused', refusal: 'paused' }));
      const card = screen.getByRole('region', { name: ONE_FAILED });
      expect(within(card).getByText(REASON_WORDS)).toBeVisible();

      await user.click(within(card).getByRole('button', { name: RETRY_NAME }));

      expect(await within(card).findByRole('alert')).toHaveTextContent(PAUSED_WORDS);
      expect(within(card).queryByText(REASON_WORDS)).not.toBeInTheDocument();
    });

    it('shows no older words while the retry waits for its answer, after a refusal too', async () => {
      const REASON_WORDS = "Couldn't find this song. Try another version of it.";
      const second = deferred<RetryOutcome>();
      const { user } = await failedCard(
        fakeAcquisition({ kind: 'refused', refusal: 'paused' }, second.promise),
      );
      const card = screen.getByRole('region', { name: ONE_FAILED });
      const button = within(card).getByRole('button', { name: RETRY_NAME });
      await user.click(button);
      expect(await within(card).findByText(PAUSED_WORDS)).toBeVisible();

      await user.click(button);

      expect(button).toHaveTextContent('Retrying…');
      expect(within(card).queryByText(PAUSED_WORDS)).not.toBeInTheDocument();
      expect(within(card).queryByText(REASON_WORDS)).not.toBeInTheDocument();
      await act(async () => {
        second.resolve({ kind: 'refused', refusal: 'paused' });
        await flushPromises();
      });
      expect(within(card).getByRole('alert')).toHaveTextContent(PAUSED_WORDS);
    });

    it('says in the list only the newer of the two: the refusal, then the reason of a new failure', async () => {
      const FIRST_REASON = "Couldn't find this song. Try another version of it.";
      const NEW_REASON = "Couldn't save this song. Try again.";
      const { receive, user } = await failedCard(
        fakeAcquisition({ kind: 'refused', refusal: 'paused' }),
      );
      await user.click(screen.getByRole('button', { name: 'See all' }));
      const list = screen.getByRole('dialog', { name: 'Downloads' });
      expect(within(list).getByText(FIRST_REASON)).toBeVisible();

      await user.click(within(list).getByRole('button', { name: RETRY_NAME }));
      expect(await within(list).findByRole('alert')).toHaveTextContent(PAUSED_WORDS);
      expect(within(list).queryByText(FIRST_REASON)).not.toBeInTheDocument();
      await receive(
        acquisitionFailedFrameFactory.build({
          id: 'evt-9',
          data: { track_id: 'track-1', reason: 'storage_failed' },
        }),
      );

      expect(within(list).getByText(NEW_REASON)).toBeVisible();
      expect(within(list).queryByText(PAUSED_WORDS)).not.toBeInTheDocument();
    });

    describe('and the server asks to wait', () => {
      const THREE_SECONDS_MS = 3_000;
      const SECOND_MS = 1_000;
      const WAIT: RetryOutcome = {
        kind: 'refused',
        refusal: { kind: 'cooling-down', waitMs: THREE_SECONDS_MS },
      };
      function waitWords(wait: string): string {
        return `This song was tried a moment ago. Retry in ${wait}.`;
      }
      const READY_WORDS = 'You can retry now.';
      const OVER_WORDS = 'This song was tried a moment ago. You can retry now.';

      async function waiting() {
        const harness = await failedCard(fakeAcquisition(WAIT, { kind: 'started' }));
        await harness.user.click(screen.getByRole('button', { name: RETRY_NAME }));
        const card = screen.getByRole('region', { name: ONE_FAILED });
        function pass(ms: number): void {
          act(() => {
            harness.clock.advance(ms);
          });
        }
        return { ...harness, card, pass };
      }

      it('counts the seconds down on the card and in the list, and then says that Retry is ready', async () => {
        const { user, card, pass } = await waiting();
        await user.click(screen.getByRole('button', { name: 'See all' }));
        const list = screen.getByRole('dialog');

        for (const wait of ['3 seconds', '2 seconds', '1 second']) {
          expect(within(card).getByText(waitWords(wait))).toBeVisible();
          expect(within(list).getByText(waitWords(wait))).toBeVisible();
          pass(SECOND_MS);
        }

        expect(within(card).getByText(OVER_WORDS)).toBeVisible();
        expect(within(list).getByText(OVER_WORDS)).toBeVisible();
        expect(screen.queryByText(ANY_WAIT)).not.toBeInTheDocument();
      });

      it('speaks the wait once and later that Retry is ready, also when the list opens and closes', async () => {
        const { user, pass } = await waiting();
        const aloud = screen.getByRole('alert');
        const heard = [aloud.textContent];
        async function openAndClose(): Promise<void> {
          await user.click(screen.getByRole('button', { name: 'See all' }));
          expect(screen.getAllByRole('alert')).toEqual([aloud]);
          await user.keyboard('{Escape}');
          expect(screen.getAllByRole('alert')).toEqual([aloud]);
          heard.push(aloud.textContent);
        }

        await openAndClose();
        pass(SECOND_MS);
        await openAndClose();
        pass(THREE_SECONDS_MS - SECOND_MS);
        await openAndClose();

        expect(heard).toEqual([waitWords('3 seconds'), waitWords('3 seconds'), '', READY_WORDS]);
      });

      it('takes another Retry before the wait is over', async () => {
        const { user, retry } = await waiting();

        await user.click(screen.getByRole('button', { name: RETRY_NAME }));

        expect(retry.asked).toEqual(['track-1', 'track-1']);
        expect(screen.queryByText(ANY_WAIT)).not.toBeInTheDocument();
      });
    });

    it('says that something went wrong when the retry breaks on a bug', async () => {
      const { user } = await failedCard(fakeAcquisition(new RangeError('a bug in the client')));

      await user.click(screen.getByRole('button', { name: 'Retry downloading First Light' }));

      expect(await screen.findByRole('alert')).toHaveTextContent(
        "Couldn't retry the download. Something went wrong. Try again.",
      );
    });

    it('says why a retry was refused in the card and in the list, also after the list was closed', async () => {
      const { user } = await failedCard(fakeAcquisition({ kind: 'refused', refusal: 'paused' }));
      const name = 'Retry downloading First Light';
      await user.click(screen.getByRole('button', { name: 'See all' }));
      await user.click(within(screen.getByRole('dialog')).getByRole('button', { name }));

      expect(within(screen.getByRole('dialog')).getByText(PAUSED_WORDS)).toBeVisible();
      expect(within(screen.getByRole('region')).getByText(PAUSED_WORDS)).toBeVisible();
      await user.keyboard('{Escape}');
      expect(within(screen.getByRole('region')).getByText(PAUSED_WORDS)).toBeVisible();
      await user.click(screen.getByRole('button', { name: 'See all' }));

      expect(within(screen.getByRole('dialog')).getByText(PAUSED_WORDS)).toBeVisible();
    });

    it('shows the same running retry on the button of the card and of the list', async () => {
      const reply = deferred<RetryOutcome>();
      const { user } = await failedCard(fakeAcquisition(reply.promise));
      await user.click(screen.getByRole('button', { name: 'Retry downloading First Light' }));

      await user.click(screen.getByRole('button', { name: 'See all' }));

      expect(screen.getAllByText('Retrying…')).toHaveLength(CARD_AND_LIST);
      await act(async () => {
        reply.resolve({ kind: 'started' });
        await flushPromises();
      });
    });

    it('still shows the row as failed, and why, when the retry is refused after a long wait', async () => {
      const reply = deferred<RetryOutcome>();
      const { user, clock } = await failedCard(fakeAcquisition(reply.promise));
      act(() => {
        clock.advance(FAILED_HOLD_MS - 1);
      });

      await user.click(screen.getByRole('button', { name: 'Retry downloading First Light' }));
      act(() => {
        clock.advance(RETRY_REPLY_MS);
      });

      const card = screen.getByRole('region', { name: ONE_FAILED });
      expect(within(card).getByText('Failed')).toBeVisible();
      expect(within(card).getByRole('button', { name: RETRY_NAME })).toHaveTextContent('Retrying…');
      await act(async () => {
        reply.resolve({ kind: 'refused', refusal: 'timeout' });
        await flushPromises();
      });
      expect(within(card).getByText('Failed')).toBeVisible();
      expect(within(card).getByRole('alert')).toHaveTextContent('may or may not have started');
    });

    it.each(['card', 'list'] as const)(
      'keeps the keyboard focus in the %s after Retry, while it runs and once it started',
      async (place) => {
        const reply = deferred<RetryOutcome>();
        const { user } = await failedCard(fakeAcquisition(reply.promise));
        if (place === 'list') await user.click(screen.getByRole('button', { name: 'See all' }));
        const home = screen.getByRole(place === 'list' ? 'dialog' : 'region');
        const button = within(home).getByRole('button', { name: RETRY_NAME });
        act(() => {
          button.focus();
        });

        await user.keyboard('{Enter}');
        expect(button).toHaveTextContent('Retrying…');
        expect(button).toBeEnabled();
        expect(button).toHaveFocus();
        await act(async () => {
          reply.resolve({ kind: 'started' });
          await flushPromises();
        });

        expect(button).not.toBeInTheDocument();
        expect(document.body).not.toHaveFocus();
        expect(home).toContainElement(focused());
      },
    );

    it.each([
      ['Tab', false],
      ['Shift+Tab', true],
    ])(
      'keeps %s inside the open list after a retry from the keyboard, where Escape still closes it',
      async (_key, shift) => {
        const { user } = await failedCard(fakeAcquisition({ kind: 'started' }));
        await user.click(screen.getByRole('button', { name: 'See all' }));
        const list = screen.getByRole('dialog');
        act(() => {
          within(list).getByRole('button', { name: RETRY_NAME }).focus();
        });
        await user.keyboard('{Enter}');
        expect(await within(list).findByText('Finding source…')).toBeVisible();

        await user.tab({ shift });
        expect(within(list).getByRole('button', { name: 'Close' })).toHaveFocus();
        await user.keyboard('{Escape}');

        expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      },
    );

    it('closes the list with Escape after a retry from the keyboard', async () => {
      const { user } = await failedCard(fakeAcquisition({ kind: 'started' }));
      await user.click(screen.getByRole('button', { name: 'See all' }));
      const list = screen.getByRole('dialog');
      act(() => {
        within(list).getByRole('button', { name: RETRY_NAME }).focus();
      });
      await user.keyboard('{Enter}');
      expect(await within(list).findByText('Finding source…')).toBeVisible();

      await user.keyboard('{Escape}');

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    it('marks the button as busy while the retry runs, so it cannot be sent twice', async () => {
      const answer = deferred<RetryOutcome>();
      const retry = fakeAcquisition(answer.promise);
      const { user } = await failedCard(retry);
      const button = screen.getByRole('button', { name: 'Retry downloading First Light' });

      await user.click(button);
      await user.click(button);

      expect(button).toHaveAttribute('aria-disabled', 'true');
      expect(button).toHaveTextContent('Retrying…');
      expect(retry.asked).toEqual(['track-1']);
      await act(async () => {
        answer.resolve({ kind: 'started' });
        await flushPromises();
      });
    });
  });

  describe('the keyboard focus when the last download leaves', () => {
    it.each([
      ['the card', 'card', 'See all', false],
      ['the open list, whose opener left with the card', 'card', 'See all', true],
      ['the strip', 'strip', STRIP_NAME, false],
      ['the open list, whose opener left with the strip', 'strip', STRIP_NAME, true],
    ] as const)('moves from %s to a place that stays', async (_what, part, opener, isListOpen) => {
      const { receive, clock, user } = setup(fakeAcquisition(), part);
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      const button = screen.getByRole('button', { name: opener });
      if (isListOpen) await user.click(button);
      else {
        act(() => {
          button.focus();
        });
      }

      act(() => {
        clock.advance(DWELL_MS);
        clock.advance(DONE_HOLD_MS);
      });

      expect(screen.queryByRole('button')).not.toBeInTheDocument();
      expect(document.body).not.toHaveFocus();
    });

    it('stays where the person is when that is not in the downloads', async () => {
      const { receive, clock, view } = setup();
      const elsewhere = document.createElement('button');
      view.baseElement.append(elsewhere);
      await receive(
        acquisitionStartedFrameFactory.build(),
        acquisitionCompletedFrameFactory.build(),
      );
      elsewhere.focus();

      act(() => {
        clock.advance(DWELL_MS);
        clock.advance(DONE_HOLD_MS);
      });

      expect(screen.queryByRole('region')).not.toBeInTheDocument();
      expect(elsewhere).toHaveFocus();
      elsewhere.remove();
    });
  });

  describe('why a replace failed', () => {
    async function failedList(frame: WireFrame): Promise<HTMLElement> {
      const { receive, user } = setup();
      await receive(acquisitionStartedFrameFactory.build(), frame);
      await user.click(await screen.findByRole('button', { name: 'See all' }));
      return screen.getByRole('dialog', { name: 'Downloads' });
    }

    it('says that the old audio still plays after a failed replace, and offers no Retry', async () => {
      const REPLACE_WORDS = "Couldn't replace the audio. The old audio still plays.";

      const dialog = await failedList(
        replaceFailedFrameFactory.build({
          data: { track_id: 'track-1', reason: 'storage_failed' },
        }),
      );

      const card = screen.getByRole('region', { name: ONE_FAILED });
      expect(within(card).getByText(REPLACE_WORDS)).toBeVisible();
      expect(within(dialog).getByText(REPLACE_WORDS)).toBeVisible();
      expect(screen.queryByRole('button', { name: RETRY_NAME })).not.toBeInTheDocument();
    });

    it('offers no Retry on a failed replace after 256 other songs came by', async () => {
      const { receive } = setup();
      await receive(
        replaceFailedFrameFactory.build(),
        ...Array.from({ length: OTHER_SONGS }, (_, index) => startedTrack(index + SECOND_SONG)),
      );

      expect(screen.queryByRole('button', { name: RETRY_NAME })).not.toBeInTheDocument();
      expect(screen.getByRole('region')).toHaveTextContent('The old audio still plays.');
    });
  });
});
