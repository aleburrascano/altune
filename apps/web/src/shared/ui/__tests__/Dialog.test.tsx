import { TelemetryProvider } from '@shared/telemetry';
import { ConfirmDialog, Dialog } from '@shared/ui';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';

function Host() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        onClick={() => {
          setOpen(true);
        }}
      >
        Open
      </button>
      {open && (
        <Dialog
          title="Rename"
          onClose={() => {
            setOpen(false);
          }}
        >
          <input aria-label="Name" />
          <button type="button">Save</button>
        </Dialog>
      )}
    </>
  );
}

describe('Dialog', () => {
  it('is a labelled modal that moves focus to its first control', async () => {
    const user = userEvent.setup();
    render(<Host />);

    await user.click(screen.getByRole('button', { name: 'Open' }));

    expect(screen.getByRole('dialog', { name: 'Rename' })).toHaveAttribute('aria-modal', 'true');
    expect(screen.getByLabelText('Name')).toHaveFocus();
  });

  it('keeps Tab and Shift+Tab inside the dialog', async () => {
    const user = userEvent.setup();
    render(<Host />);
    await user.click(screen.getByRole('button', { name: 'Open' }));

    await user.tab();
    expect(screen.getByRole('button', { name: 'Save' })).toHaveFocus();
    await user.tab();
    expect(screen.getByLabelText('Name')).toHaveFocus();
    await user.tab({ shift: true });
    expect(screen.getByRole('button', { name: 'Save' })).toHaveFocus();
  });

  it('closes on Escape and gives focus back to the button that opened it', async () => {
    const user = userEvent.setup();
    render(<Host />);
    await user.click(screen.getByRole('button', { name: 'Open' }));

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Open' })).toHaveFocus();
  });
});

describe('Dialog that starts on itself', () => {
  it('takes the focus as a whole, so a long list is read from its top', () => {
    render(
      <Dialog title="Downloads" startsOn="panel" onClose={() => undefined}>
        <button type="button">Retry</button>
      </Dialog>,
    );

    expect(screen.getByRole('dialog', { name: 'Downloads' })).toHaveFocus();
  });
});

describe('Dialog heading and width', () => {
  it('shows what it is about under the title and widens on request', () => {
    render(
      <Dialog
        title="Add to playlist"
        subtitle="First Light — Ada Artist"
        wide
        onClose={() => undefined}
      >
        <p>Body</p>
      </Dialog>,
    );

    expect(screen.getByRole('dialog', { name: 'Add to playlist' })).toHaveClass('wide');
    expect(screen.getByText('First Light — Ada Artist')).toBeVisible();
  });
});

function Rerendering() {
  const [count, setCount] = useState(0);
  return (
    <Dialog title="Busy" onClose={() => undefined}>
      <button type="button">First</button>
      <button
        type="button"
        onClick={() => {
          setCount((value) => value + 1);
        }}
      >
        {`Bump ${String(count)}`}
      </button>
    </Dialog>
  );
}

describe('Dialog when its parent re-renders', () => {
  it('keeps focus on the control the person is on', async () => {
    const user = userEvent.setup();
    render(<Rerendering />);
    await user.tab();
    expect(screen.getByRole('button', { name: 'Bump 0' })).toHaveFocus();

    await user.keyboard('{Enter}');

    expect(screen.getByRole('button', { name: 'Bump 1' })).toHaveFocus();
  });
});

describe('ConfirmDialog', () => {
  function confirming(busy: boolean, failure: string | null) {
    const calls: string[] = [];
    const recorded = recordingTelemetry();
    render(
      <TelemetryProvider telemetry={recorded.telemetry}>
        <ConfirmDialog
          title="Delete track"
          message="Delete it?"
          confirmLabel="Delete"
          busy={busy}
          failure={failure}
          confirmAction="library-browse.track.delete"
          cancelAction="library-browse.track-delete.cancel"
          onConfirm={() => {
            calls.push('confirm');
          }}
          onClose={() => {
            calls.push('close');
          }}
        />
      </TelemetryProvider>,
    );
    return { calls, recorded, user: userEvent.setup() };
  }

  it('asks, and confirms or cancels, recording each act with the caller action', async () => {
    const { calls, recorded, user } = confirming(false, null);

    expect(screen.getByText('Delete it?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Delete' }));
    await user.click(screen.getByRole('button', { name: 'Cancel' }));

    expect(calls).toEqual(['confirm', 'close']);
    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track.delete' },
      { action: 'library-browse.track-delete.cancel' },
    ]);
  });

  it('disables the confirm button while working and shows a failure as an alert', () => {
    confirming(true, "Couldn't delete. Try again.");

    expect(screen.getByRole('button', { name: 'Working…' })).toBeDisabled();
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't delete. Try again.");
  });
});
