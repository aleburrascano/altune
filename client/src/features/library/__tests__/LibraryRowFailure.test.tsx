import React from 'react';
import { parseJson, partialOf, recordedRequests } from '@testing/typedDoubles';
import { act, render, waitFor } from '@testing-library/react-native';
import { asTrackId } from '@shared/catalog';
import { freshLibraryAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import type { LibraryAcquisition } from '@features/library';
import { HttpLibraryPorts } from '@features/library/__tests__/HttpLibraryPorts';
import type { FailedAcquisition, TrackFields } from '@shared/catalog';
import { trackResponseFactory } from '@testing/factories';
import { signInTestUser } from '@testing/signInTestUser';
import { LibraryRowFailure } from '@features/library/view/LibraryRowFailure';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const TELEMETRY_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;

type FailedTrack = TrackFields & FailedAcquisition;

function failedTrack(overrides: Partial<FailedTrack> = {}): FailedTrack {
  return partialOf<FailedTrack>(
    trackResponseFactory.build(
      Object.assign(
        {
          id: asTrackId('t-1'),
          title: 'Idioteque',
          artist: 'Radiohead',
          album: null,
          duration_seconds: 300,
          added_at: '2026-01-01T00:00:00Z',
          artwork_url: null,
          year: null,
          genre: null,
          track_number: null,
          album_artist: null,
          isrc: null,
          audio_ref: null,
          acquisition_status: 'failed',
          failure_reason: 'no_source',
          failure_message: 'No source found',
        },
        overrides,
      ),
    ),
  );
}

interface SentEvent {
  type: string;
  payload: Record<string, unknown>;
}

function sentEvents(): SentEvent[] {
  return recordedRequests<{ path: string; body: string }>()
    .filter((request) => isEventPath(request.path))
    .map((request) => {
      const { type, payload } = parseJson<SentEvent>(request.body);
      delete payload['session_id'];
      return { type, payload };
    });
}

async function settleTelemetry(): Promise<void> {
  await act(async () => {
    await flushPromises();
  });
}

let acquisition: LibraryAcquisition;

function renderRow(ui: React.ReactElement) {
  return render(ui, {
    wrapper: ({ children }: React.PropsWithChildren) => (
      <HttpLibraryPorts acquisition={acquisition}>{children}</HttpLibraryPorts>
    ),
  });
}

beforeEach(async () => {
  await signInTestUser();
  __http.reply(TELEMETRY_ROUTE, { status: HTTP_ACCEPTED });
  acquisition = freshLibraryAcquisition();
});

describe('LibraryRowFailure — failure_shown telemetry', () => {
  it('records failure_shown with the displayed message once rendered', async () => {
    renderRow(<LibraryRowFailure track={failedTrack()} retrying={false} onRetry={jest.fn()} />);

    await waitFor(() =>
      expect(sentEvents()).toEqual([
        {
          type: 'acquisition_ui',
          payload: { track_id: 't-1', action: 'failure_shown', message: 'No source found' },
        },
      ]),
    );
  });

  it('does not record while the row shows its retrying state', async () => {
    renderRow(<LibraryRowFailure track={failedTrack()} retrying onRetry={jest.fn()} />);
    await settleTelemetry();

    expect(sentEvents()).toEqual([]);
  });

  it('does not repeat the same message on a re-render', async () => {
    const { rerender } = renderRow(
      <LibraryRowFailure track={failedTrack()} retrying={false} onRetry={jest.fn()} />,
    );
    rerender(<LibraryRowFailure track={failedTrack()} retrying={false} onRetry={jest.fn()} />);

    await settleTelemetry();

    expect(sentEvents()).toHaveLength(1);
  });
});
