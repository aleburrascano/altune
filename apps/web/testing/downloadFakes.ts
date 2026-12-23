import type { DownloadsService } from '@features/download';
import { createDownloadsService } from '@features/download';
import type { ServerFrame } from '@features/download/core/frames';
import type { ListedTrack } from '@features/download/core/lifecycle';
import type { RetryOutcome } from '@features/download/core/retry';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type {
  AcquisitionPort,
  RunningTracks,
  StreamOpener,
  StreamRequest,
} from '@features/download/ports/downloadPorts';
import { ApiError } from '@shared/failure';
import { recordingTelemetry } from '@testing/telemetryFakes';

export interface WireFrame {
  readonly id?: string;
  readonly event: string;
  readonly data: unknown;
}

export function serverFrameOf(frame: WireFrame): ServerFrame {
  const fields = Object.assign({}, frame.data);
  return {
    id: frame.id ?? '',
    event: frame.event,
    data: Object.fromEntries(Object.entries(fields)),
  };
}

export function sseText(frame: WireFrame): string {
  const id = frame.id === undefined ? '' : `id: ${frame.id}\n`;
  return `${id}event: ${frame.event}\ndata: ${JSON.stringify(frame.data)}\n\n`;
}

interface Timer {
  readonly at: number;
  readonly run: () => void;
}

interface FakeScheduler {
  readonly now: () => number;
  readonly sleep: (ms: number) => void;
  readonly setBack: (ms: number) => void;
  readonly scheduler: {
    after(ms: number, run: () => void): () => void;
  };
  advance(ms: number): void;
  pending(): number;
}

export function fakeScheduler(): FakeScheduler {
  let now = 0;
  let behind = 0;
  const timers = new Set<Timer>();
  function dueBy(limit: number): Timer | undefined {
    return [...timers]
      .filter((timer) => timer.at <= limit)
      .sort((left, right) => left.at - right.at)[0];
  }
  return {
    pending: () => timers.size,
    now: () => now - behind,
    sleep: (ms) => {
      now += ms;
    },
    setBack: (ms) => {
      behind += ms;
    },
    scheduler: {
      after: (ms, run) => {
        const timer: Timer = { at: now + ms, run };
        timers.add(timer);
        return () => {
          timers.delete(timer);
        };
      },
    },
    advance: (ms) => {
      const limit = now + ms;
      for (let next = dueBy(limit); next !== undefined; next = dueBy(limit)) {
        timers.delete(next);
        now = Math.max(now, next.at);
        next.run();
      }
      now = limit;
    },
  };
}

type Piece =
  | { readonly kind: 'text'; readonly text: string }
  | { readonly kind: 'end' }
  | { readonly kind: 'error'; readonly error: Error };

interface LiveStream {
  readonly chunks: AsyncIterable<string>;
  push(text: string): void;
  end(): void;
  fail(error: Error): void;
}

function liveStream(signal: AbortSignal): LiveStream {
  const pieces: Piece[] = [];
  const wakers: (() => void)[] = [];
  function add(piece: Piece): void {
    pieces.push(piece);
    wakers.splice(0).forEach((wake) => {
      wake();
    });
  }
  signal.addEventListener('abort', () => {
    add({ kind: 'error', error: new DOMException('aborted', 'AbortError') });
  });
  async function* iterate(): AsyncGenerator<string> {
    for (;;) {
      const piece = pieces.shift();
      if (piece === undefined) {
        await new Promise<void>((wake) => {
          wakers.push(wake);
        });
      } else if (piece.kind === 'end') {
        return;
      } else if (piece.kind === 'error') {
        throw piece.error;
      } else {
        yield piece.text;
      }
    }
  }
  return {
    chunks: iterate(),
    push: (text) => {
      add({ kind: 'text', text });
    },
    end: () => {
      add({ kind: 'end' });
    },
    fail: (error) => {
      add({ kind: 'error', error });
    },
  };
}

export type OpenStep =
  | { readonly kind: 'live' }
  | { readonly kind: 'refused'; readonly status: number; readonly waitMs?: number }
  | { readonly kind: 'throws'; readonly error: Error }
  | { readonly kind: 'hangs' };

interface FakeOpener {
  readonly opener: StreamOpener;
  readonly requests: StreamRequest[];
  readonly streams: LiveStream[];
}

export function fakeOpener(...steps: readonly OpenStep[]): FakeOpener {
  const requests: StreamRequest[] = [];
  const streams: LiveStream[] = [];
  return {
    requests,
    streams,
    opener: {
      open: (request) => {
        requests.push(request);
        const step = steps[requests.length - 1];
        if (step === undefined) return Promise.reject(new Error('no open step scripted'));
        if (step.kind === 'throws') return Promise.reject(step.error);
        if (step.kind === 'hangs') {
          return new Promise((_settle, fail) => {
            request.signal.addEventListener('abort', () => {
              fail(new DOMException('aborted', 'AbortError'));
            });
          });
        }
        if (step.kind === 'refused') {
          return Promise.resolve({
            kind: 'refused',
            error: new ApiError(step.status, 'refused', undefined, undefined, {
              waitMs: step.waitMs,
            }),
          });
        }
        const stream = liveStream(request.signal);
        streams.push(stream);
        return Promise.resolve({ kind: 'open', chunks: stream.chunks });
      },
    },
  };
}

type RunningGiven = readonly ListedTrack[] | RunningTracks;

const NOTHING_RUNNING: RunningTracks = { tracks: [], hasMore: false, total: 0 };

function runningTracks(given: RunningGiven): RunningTracks {
  return 'tracks' in given ? given : { tracks: given, hasMore: false, total: given.length };
}

export const MISSING_TRACK: TrackStatusReport = { status: 'missing' };

export type RetryAnswer = RetryOutcome | Promise<RetryOutcome> | Error;
type StatusAnswer = TrackStatusReport | Promise<TrackStatusReport> | Error;
type RunningAnswer = RunningGiven | Promise<RunningGiven> | Error;

export interface FakeAcquisition {
  readonly lists: RunningAnswer[];
  readonly listsAsked: () => number;
  readonly port: AcquisitionPort;
  readonly asked: string[];
  readonly reports: StatusAnswer[];
  readonly statusAsked: string[];
}

export function fakeAcquisition(...outcomes: readonly RetryAnswer[]): FakeAcquisition {
  const answers = [...outcomes];
  const asked: string[] = [];
  const reports: StatusAnswer[] = [];
  const statusAsked: string[] = [];
  const lists: RunningAnswer[] = [];
  let listsAsked = 0;
  return {
    lists,
    listsAsked: () => listsAsked,
    asked,
    reports,
    statusAsked,
    port: {
      retry: (trackId) => {
        asked.push(trackId);
        const answer = answers.shift() ?? { kind: 'refused', refusal: 'unknown' };
        return answer instanceof Error ? Promise.reject(answer) : Promise.resolve(answer);
      },
      status: (trackId) => {
        statusAsked.push(trackId);
        const report = reports.shift();
        if (report instanceof Error) return Promise.reject(report);
        return Promise.resolve(report ?? { status: 'unknown' });
      },
      running: async () => {
        listsAsked += 1;
        const list = await (lists.shift() ?? NOTHING_RUNNING);
        if (list instanceof Error) throw list;
        return runningTracks(list);
      },
    },
  };
}

export function fakeDownloadsService(): DownloadsService {
  return createDownloadsService({
    opener: fakeOpener({ kind: 'hangs' }).opener,
    acquisition: fakeAcquisition({ kind: 'started' }).port,
    scheduler: fakeScheduler().scheduler,
    now: () => 0,
    telemetry: recordingTelemetry().telemetry,
    log: { warn: () => undefined },
    random: () => 0,
    onLibraryFrame: () => false,
    onLibraryChanged: () => undefined,
  });
}
