import { ApiError } from '@shared/failure';
import { TelemetryProvider } from '@shared/telemetry';
import { ActionMessages, EmptyState, Loading, Notice, RetryNotice } from '@shared/ui';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

describe('Notice', () => {
  it('announces a bad notice as an alert and leaves the others quiet', () => {
    render(
      <>
        <Notice kind="bad">It broke.</Notice>
        <Notice kind="ok">It worked.</Notice>
        <Notice kind="info">Already there.</Notice>
        <Notice kind="warn">Careful.</Notice>
      </>,
    );

    expect(screen.getAllByRole('alert')).toHaveLength(1);
    expect(screen.getByRole('alert')).toHaveTextContent('It broke.');
    expect(screen.getByText('It worked.')).toBeVisible();
  });

  it('lists every line it is given, a repeated one too', () => {
    render(
      <Notice kind="bad" lines={['Too short.', 'Too short.', 'No digit.']}>
        Choose a stronger password.
      </Notice>,
    );

    const items = screen.getAllByRole('listitem');
    expect(items.map((item) => item.textContent)).toEqual([
      'Too short.',
      'Too short.',
      'No digit.',
    ]);
  });

  it('keeps a message with a line break as one plain message', () => {
    render(<Notice kind="warn">{'First\nSecond'}</Notice>);

    expect(screen.queryByRole('listitem')).not.toBeInTheDocument();
    expect(screen.getByText('First Second')).toBeVisible();
  });
});

describe('RetryNotice', () => {
  it('says what failed and records the retry', async () => {
    const recorded = recordingTelemetry();
    const retried: string[] = [];
    render(
      <TelemetryProvider telemetry={recorded.telemetry}>
        <RetryNotice
          text="Couldn't load your songs. Try again."
          action="library-browse.tracks.retry"
          onRetry={() => {
            retried.push('retry');
          }}
        />
      </TelemetryProvider>,
    );

    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load your songs. Try again.");
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));

    expect(retried).toEqual(['retry']);
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.tracks.retry' }]);
  });
});

describe('RetryNotice heading', () => {
  const STATUS_BAD_REQUEST = 400;
  const STATUS_UNAVAILABLE = 503;

  function renderFailure(error: unknown) {
    render(
      <TelemetryProvider telemetry={recordingTelemetry().telemetry}>
        <RetryNotice
          text="Couldn't load your songs. Something went wrong."
          action="library-browse.tracks.retry"
          onRetry={() => undefined}
          error={error}
        />
      </TelemetryProvider>,
    );
  }

  it('uses the title of the problem as the heading when no specific message exists', () => {
    renderFailure(
      new ApiError(STATUS_BAD_REQUEST, 'detail', undefined, undefined, { title: 'Bad query' }),
    );

    expect(screen.getByRole('alert')).toHaveTextContent('Bad query');
    expect(screen.getByText('Bad query').tagName).toBe('STRONG');
  });

  it('leaves the heading out when the kind of failure has its own message', () => {
    renderFailure(
      new ApiError(STATUS_UNAVAILABLE, 'detail', undefined, undefined, {
        title: 'Service Unavailable',
      }),
    );

    expect(screen.queryByText('Service Unavailable')).not.toBeInTheDocument();
  });

  it('leaves the heading out when the problem has no title', () => {
    renderFailure(new ApiError(STATUS_BAD_REQUEST, 'detail', undefined));

    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load your songs.");
    expect(screen.queryByRole('strong')).not.toBeInTheDocument();
  });
});

describe('Loading and EmptyState', () => {
  it('shows a busy status with its words', () => {
    render(<Loading label="Loading your songs…" />);

    expect(screen.getByRole('status')).toHaveTextContent('Loading your songs…');
    expect(screen.getByRole('status')).toHaveAttribute('aria-busy', 'true');
  });

  it('shows an optional title, the words and an action', () => {
    render(
      <EmptyState title="No songs yet" action={<a href="/search">Find music</a>}>
        Save a song to see it here.
      </EmptyState>,
    );

    expect(screen.getByRole('heading', { name: 'No songs yet' })).toBeVisible();
    expect(screen.getByText('Save a song to see it here.')).toBeVisible();
    expect(screen.getByRole('link', { name: 'Find music' })).toBeVisible();
  });
});

describe('ActionMessages', () => {
  it('keeps a status region for the notice and shows a failure as an alert', () => {
    render(<ActionMessages notice="Added to the queue." failure="Couldn't do it." />);

    expect(screen.getByRole('status')).toHaveTextContent('Added to the queue.');
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't do it.");
  });
});
