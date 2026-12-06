import { readdirSync, readFileSync } from 'fs';
import { join } from 'path';
import { inspect } from 'util';

import { Event } from 'react-native-track-player';
import { asTrackId } from '@shared/catalog';
import { ignoringNativeRejection } from '@features/playback/adapters/native/createNativePlaybackActions';
import {
  createTestPlaybackService,
  createTestSession,
  resetPlaybackHealth,
  createMemoryPlaybackPort,
  testStores,
} from '@features/playback/__tests__/fakes';
import { repairActiveToStreaming as repairActiveToStreamingOn } from '@features/playback/adapters/native/nativeTrackSwap';
import { reportingQueueFailure as reportingQueueFailureOn } from '@features/playback/adapters/native/queueFailureReport';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { redactPlaybackErrorMessage, warnPlayback } from '@features/playback/core/errors';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';
import { EVENT_ROUTES } from '@testing/eventRoutes';
const { __http } = require('@testing/doubles/fetch.js');
const HEALTH_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;

const RAW_ERROR_ARGUMENT_PATTERN = /error:\s*(err|e|error)\b|,\s*(err|e|error)\s*,?\s*$/;
const OFFENDER_EXCERPT_LENGTH = 80;
const REDACTION_CAP = 500;
const FILLER_REPEATS_BEFORE_JWT = 236;

function leaky(): Error {
  return new Error(
    'GET https://cdn.example/a.mp3?X-Amz-Signature=deadbeef failed, Authorization: Bearer abc.def.ghi',
  );
}
let logs: RecordedLogs;
let session: NativeSession;

function useFailingPresign(error: Error): void {
  session = createTestSession({
    ...createMemoryPlaybackPort(),
    fetchAudioUrls: () => Promise.reject(error),
  });
}

function playbackService(): Promise<void> {
  return createTestPlaybackService(session)();
}

function repairActiveToStreaming(track: Parameters<typeof repairActiveToStreamingOn>[1]) {
  return repairActiveToStreamingOn(session, track);
}

function reportingQueueFailure(
  getKey: Parameters<typeof reportingQueueFailureOn>[1],
  op: Parameters<typeof reportingQueueFailureOn>[2],
  run: Parameters<typeof reportingQueueFailureOn>[3],
) {
  return reportingQueueFailureOn(testStores(), getKey, op, run);
}

const REDACTION_MARKER_PATTERN = /\[redacted/;
const LEAKED_SECRET_PATTERN = /deadbeef|X-Amz|abc\.def|cdn\.example/;
const SIGNATURE_OR_TOKEN_PATTERN = /deadbeef|abc\.def/;
const WARNING_CALL_PATTERN = /\bwarn\(([\s\S]*?)\);/g;

function expectLoggedClean(): void {
  const logged = inspect(logs.warnings, { depth: 6 });
  expect(logged).toMatch(REDACTION_MARKER_PATTERN);
  expect(logged).not.toMatch(LEAKED_SECRET_PATTERN);
}

beforeEach(async () => {
  await signInTestUser();
  __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
  logs = recordLogs();
  resetPlaybackHealth();
  session = createTestSession();
});

describe('playback logs redact rejections', () => {
  function track() {
    return libraryTrack({ source: { kind: 'library', trackId: asTrackId('t1') } });
  }

  it('swap-path presign failure', async () => {
    useFailingPresign(leaky());
    await repairActiveToStreaming(track());
    expectLoggedClean();
  });

  it('ignored native command rejection', async () => {
    await ignoringNativeRejection(() => Promise.reject(leaky()));
    expectLoggedClean();
  });

  it('native queue mutation failure', async () => {
    await reportingQueueFailure(
      () => null,
      'add',
      () => Promise.reject(leaky()),
    );
    expectLoggedClean();
  });
});

describe('warnPlayback', () => {
  it('prefixes the message and puts the redacted failure under error beside the context', () => {
    warnPlayback('demo failed', { stage: 'x' }, leaky());
    expect(logs.warnings).toContainEqual([
      '[playback] demo failed',
      {
        stage: 'x',
        error: {
          kind: expect.any(String),
          message: expect.not.stringMatching(SIGNATURE_OR_TOKEN_PATTERN),
        },
      },
    ]);
    expectLoggedClean();
  });
});

const TYPESCRIPT_FILE_PATTERN = /\.tsx?$/;

function isTypeScriptFile(name: string): boolean {
  return TYPESCRIPT_FILE_PATTERN.test(name);
}

function sourceFilesUnder(dir: string): string[] {
  const found: string[] = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory() && entry.name !== '__tests__') found.push(...sourceFilesUnder(path));
    else if (isTypeScriptFile(entry.name)) found.push(path);
  }
  return found;
}

describe('source guard', () => {
  const root = join(__dirname, '..');
  const files = sourceFilesUnder(root);

  it('never passes a raw caught error to a warning', () => {
    const offenders: string[] = [];
    for (const file of files) {
      const src = readFileSync(file, 'utf8');
      for (const m of src.matchAll(WARNING_CALL_PATTERN)) {
        if (RAW_ERROR_ARGUMENT_PATTERN.test(m[1]!))
          offenders.push(`${file}: ${m[0].slice(0, OFFENDER_EXCERPT_LENGTH)}`);
      }
    }
    expect(offenders).toEqual([]);
  });
});

describe('unmapped native playback error log', () => {
  it('redacts a tokenized URL in the native message', async () => {
    const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));
    await playbackService();
    const registration = __player
      .calls('addEventListener')
      .find(([event]) => event === Event.PlaybackError);
    const listener = registration?.[1];
    if (typeof listener !== 'function') throw new Error('no PlaybackError listener was registered');
    Reflect.apply(listener, undefined, [
      { code: 'android-audio-track-init-failed', message: leaky().message },
    ]);
    await flushPromises();
    expectLoggedClean();
  });
});

describe('redactPlaybackErrorMessage truncation boundary', () => {
  it('leaves no JWT fragment when the 500-char cut falls before its second dot', () => {
    const jwt = 'eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.c2lnbmF0dXJl';
    const message = `${'x '.repeat(FILLER_REPEATS_BEFORE_JWT)}${jwt}`;
    expect(message.indexOf('.', message.indexOf('.') + 1)).toBeGreaterThan(REDACTION_CAP);
    const result = redactPlaybackErrorMessage(message);
    expect(result).not.toContain('eyJ');
    expect(result.length).toBeLessThanOrEqual(REDACTION_CAP);
  });
});
