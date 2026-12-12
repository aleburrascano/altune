import { TelemetryProvider } from '@shared/telemetry';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { ErrorBoundary } from '@/web/view/ErrorBoundary';

function Broken(): never {
  throw new Error('render failed');
}

describe('the error boundary', () => {
  it('[app-shell.boundary.retry] reports the failure, tells the person and offers to try again', async () => {
    const { telemetry, errors, events } = recordingTelemetry();
    const user = userEvent.setup();
    render(
      <TelemetryProvider telemetry={telemetry}>
        <ErrorBoundary>
          <Broken />
        </ErrorBoundary>
      </TelemetryProvider>,
    );

    expect(screen.getByRole('alert')).toHaveTextContent('Something went wrong');
    expect(errors.map(({ source }) => source)).toEqual(['boundary']);
    expect(errors[0]?.error).toMatchObject({ message: 'render failed' });
    await user.click(screen.getByRole('button', { name: 'Try again' }));
    expect(screen.getByRole('alert')).toBeInTheDocument();
    expect(events).toEqual([
      { type: 'action_performed', payload: { action: 'app-shell.boundary.retry' } },
    ]);
  });

  it('shows its children when nothing fails', () => {
    render(
      <ErrorBoundary>
        <p>fine</p>
      </ErrorBoundary>,
    );
    expect(screen.getByText('fine')).toBeInTheDocument();
  });
});
