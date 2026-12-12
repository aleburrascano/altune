import {
  ActionButton,
  ActionLink,
  ActionNavLink,
  SubmitButton,
  usePerformAction,
} from '@shared/actions';
import { buildScreenView, TelemetryProvider } from '@shared/telemetry';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

const GO_HOME = 'app-shell.not-found.go-home';
const TAB = 'app-shell.tab.select';
const RETRY = 'app-shell.boundary.retry';

function PerformsOnItsOwn() {
  const perform = usePerformAction();
  return (
    <ActionButton
      action={RETRY}
      onAct={() => {
        perform(TAB, buildScreenView());
      }}
    >
      Own event
    </ActionButton>
  );
}

describe('the action wrapper', () => {
  it('records action_performed with the catalog name, then runs what the control does', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = userEvent.setup();
    const done: string[] = [];
    render(
      <TelemetryProvider telemetry={telemetry}>
        <ActionButton
          action={RETRY}
          onAct={() => {
            done.push(`after ${String(events.length)} recorded`);
          }}
        >
          Try again
        </ActionButton>
      </TelemetryProvider>,
    );

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(events).toEqual([{ type: 'action_performed', payload: { action: RETRY } }]);
    expect(done).toEqual(['after 1 recorded']);
  });

  it('keeps the native button: focus, keyboard and disabled all work', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = userEvent.setup();
    render(
      <TelemetryProvider telemetry={telemetry}>
        <ActionButton action={RETRY} onAct={() => undefined}>
          Press
        </ActionButton>
        <ActionButton action={RETRY} onAct={() => undefined} disabled>
          Blocked
        </ActionButton>
      </TelemetryProvider>,
    );

    await user.tab();
    expect(screen.getByRole('button', { name: 'Press' })).toHaveFocus();
    await user.keyboard('{Enter}');
    await user.click(screen.getByRole('button', { name: 'Blocked' }));

    expect(events).toHaveLength(1);
  });

  it('sends the action own event instead of action_performed when it has one', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = userEvent.setup();
    render(
      <TelemetryProvider telemetry={telemetry}>
        <PerformsOnItsOwn />
      </TelemetryProvider>,
    );

    await user.click(screen.getByRole('button', { name: 'Own event' }));

    expect(events.map((event) => event.type)).toEqual(['action_performed', 'screen_view']);
  });

  it('records a link and a nav link, and still follows them', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = userEvent.setup();
    render(
      <TelemetryProvider telemetry={telemetry}>
        <MemoryRouter>
          <ActionLink action={GO_HOME} to="/">
            Home
          </ActionLink>
          <ActionNavLink action={TAB} to="/search">
            Search
          </ActionNavLink>
        </MemoryRouter>
      </TelemetryProvider>,
    );

    await user.click(screen.getByRole('link', { name: 'Home' }));
    await user.click(screen.getByRole('link', { name: 'Search' }));

    expect(events.map((event) => event.payload?.action)).toEqual([GO_HOME, TAB]);
    expect(screen.getByRole('link', { name: 'Search' })).toHaveAttribute('aria-current', 'page');
  });

  it('leaves the recording to a guarded handler, which can refuse the press', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = userEvent.setup();
    const pressed: string[] = [];
    render(
      <TelemetryProvider telemetry={telemetry}>
        <MemoryRouter>
          <ActionButton
            action={RETRY}
            onGuardedAct={() => {
              pressed.push('button');
            }}
          >
            Guarded
          </ActionButton>
          <ActionLink
            action={GO_HOME}
            to="/"
            onGuardedAct={() => {
              pressed.push('link');
            }}
          >
            Guarded link
          </ActionLink>
        </MemoryRouter>
      </TelemetryProvider>,
    );

    await user.click(screen.getByRole('button', { name: 'Guarded' }));
    await user.click(screen.getByRole('link', { name: 'Guarded link' }));

    expect(pressed).toEqual(['button', 'link']);
    expect(events).toEqual([]);
  });

  it('draws a submit button that submits its form and records nothing itself', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = userEvent.setup();
    const submitted: string[] = [];
    render(
      <TelemetryProvider telemetry={telemetry}>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            submitted.push('form');
          }}
        >
          <SubmitButton>Save</SubmitButton>
        </form>
      </TelemetryProvider>,
    );

    await user.click(screen.getByRole('button', { name: 'Save' }));

    expect(submitted).toEqual(['form']);
    expect(events).toEqual([]);
  });

  it('works with no telemetry provider and records nothing', async () => {
    const user = userEvent.setup();
    const done: string[] = [];
    render(
      <ActionButton
        action={RETRY}
        onAct={() => {
          done.push('ran');
        }}
      >
        Go
      </ActionButton>,
    );

    await user.click(screen.getByRole('button', { name: 'Go' }));

    expect(done).toEqual(['ran']);
  });
});
