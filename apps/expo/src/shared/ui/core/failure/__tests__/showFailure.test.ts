import { recordDialogs, type RecordedDialogs } from '@testing/recordDialogs';
import { signInTestUser } from '@testing/signInTestUser';
import { asTrackId } from '@shared/catalog';

import { createShowFailure, type ShowFailureAlert } from '@shared/ui';
import { EVENT_ROUTES } from '@testing/eventRoutes';
import { testTelemetry } from '@testing/test/services';
import { parseJson } from '@testing/typedDoubles';
const { __http } = require('@testing/doubles/fetch.js');

const SETTLE_TICKS = 20;
const MAX_RECORDED_MESSAGE = 200;
const OVERFLOW = 50;

interface RecordedEvent {
  type: string;
  payload: Record<string, unknown>;
}
interface RecordedRequest {
  body: string;
}

let dialogs: RecordedDialogs;
let showFailureAlert: ShowFailureAlert;

async function settle(): Promise<void> {
  for (let i = 0; i < SETTLE_TICKS; i += 1) await Promise.resolve();
}

function recordedEvents(): RecordedEvent[] {
  return __http.requests.map((request: RecordedRequest) => parseJson<RecordedEvent>(request.body));
}

beforeEach(async () => {
  __http.reply(EVENT_ROUTES, { status: 202 });
  await signInTestUser();
  dialogs = recordDialogs();
  showFailureAlert = createShowFailure({ telemetry: testTelemetry, dialogs });
});

describe('showFailureAlert', () => {
  it('records one failure_shown then shows the alert once', async () => {
    showFailureAlert({
      surface: 'library.retry',
      title: 'Oops',
      message: 'Nope',
      trackId: asTrackId('t1'),
    });
    expect(dialogs.alerts).toEqual([['Oops', 'Nope']]);
    await settle();

    const events = recordedEvents();
    expect(events).toHaveLength(1);
    expect(events[0]?.type).toBe('failure_shown');
    expect(events[0]?.payload).toMatchObject({
      surface: 'library.retry',
      message: 'Nope',
      track_id: 't1',
    });
  });

  it('caps the recorded message at 200 chars but alerts the full text', async () => {
    const message = 'x'.repeat(MAX_RECORDED_MESSAGE + OVERFLOW);

    showFailureAlert({ surface: 's', title: 'T', message });
    await settle();

    expect(String(recordedEvents()[0]?.payload.message).length).toBe(MAX_RECORDED_MESSAGE);
    expect(dialogs.alerts).toEqual([['T', message]]);
  });

  it('omits the track id from the recorded event when the failure has none', async () => {
    showFailureAlert({ surface: 's', title: 'T', message: 'M' });
    await settle();

    expect(recordedEvents()[0]?.payload).not.toHaveProperty('track_id');
  });
});
