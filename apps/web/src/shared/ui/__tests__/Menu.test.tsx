import { TelemetryProvider } from '@shared/telemetry';
import { Menu, MenuItem } from '@shared/ui';
import { expectAccessible } from '@testing/axe';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

function renderMenu(picked: string[]) {
  const recorded = recordingTelemetry();
  render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <Menu label="More actions" action="library-browse.track-menu.open" heading="Bodysnatchers">
        {(close) => (
          <>
            <MenuItem
              action="library-browse.track.play"
              icon="play"
              onAct={() => {
                close();
                picked.push('play');
              }}
            >
              Play
            </MenuItem>
            <MenuItem
              action="library-browse.track-number.set"
              icon="sort"
              disabled
              onAct={() => {
                picked.push('number');
              }}
            >
              Set number
            </MenuItem>
            <MenuItem
              danger
              action="library-browse.track-delete.open"
              icon="delete"
              onAct={() => {
                close();
                picked.push('delete');
              }}
            >
              Delete
            </MenuItem>
          </>
        )}
      </Menu>
    </TelemetryProvider>,
  );
  return { user: userEvent.setup(), recorded };
}

describe('Menu', () => {
  it('opens on its button, records the opening, names its items by their own text and has no axe violations', async () => {
    const { user, recorded } = renderMenu([]);
    const trigger = screen.getByRole('button', { name: 'More actions' });
    expect(trigger).toHaveAttribute('aria-expanded', 'false');

    await user.click(trigger);

    expect(trigger).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByText('Bodysnatchers')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Play' })).toHaveFocus();
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.track-menu.open' }]);
    await expectAccessible();
  });

  it('runs an item, closes, and gives focus back to its button', async () => {
    const picked: string[] = [];
    const { user } = renderMenu(picked);
    await user.click(screen.getByRole('button', { name: 'More actions' }));

    await user.click(screen.getByRole('button', { name: 'Delete' }));

    expect(picked).toEqual(['delete']);
    expect(screen.queryByRole('button', { name: 'Play' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'More actions' })).toHaveFocus();
  });

  it('moves between enabled items with the arrow keys and closes on Escape', async () => {
    const { user } = renderMenu([]);
    await user.click(screen.getByRole('button', { name: 'More actions' }));

    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('button', { name: 'Delete' })).toHaveFocus();
    await user.keyboard('{ArrowUp}');
    expect(screen.getByRole('button', { name: 'Play' })).toHaveFocus();
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('button', { name: 'Play' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'More actions' })).toHaveFocus();
  });

  it('closes when the person presses outside it', async () => {
    const { user } = renderMenu([]);
    await user.click(screen.getByRole('button', { name: 'More actions' }));

    await user.click(document.body);

    expect(screen.queryByRole('button', { name: 'Play' })).not.toBeInTheDocument();
  });

  it('does not run a disabled item', async () => {
    const picked: string[] = [];
    const { user } = renderMenu(picked);
    await user.click(screen.getByRole('button', { name: 'More actions' }));

    await user.click(screen.getByRole('button', { name: 'Set number' }));

    expect(picked).toEqual([]);
  });

  it('stays open when the menu itself scrolls, and closes when the page does', async () => {
    const { user } = renderMenu([]);
    await user.click(screen.getByRole('button', { name: 'More actions' }));
    const item = screen.getByRole('button', { name: 'Delete' });

    fireEvent.scroll(item.closest('.menu') ?? item);
    expect(screen.getByRole('button', { name: 'Delete' })).toBeVisible();

    fireEvent.scroll(document.body);
    expect(screen.queryByRole('button', { name: 'Delete' })).not.toBeInTheDocument();
  });

  it('records the opening and not the closing when its button is pressed again', async () => {
    const { user, recorded } = renderMenu([]);
    const trigger = screen.getByRole('button', { name: 'More actions' });

    await user.click(trigger);
    await user.click(trigger);
    expect(screen.queryByRole('button', { name: 'Play' })).not.toBeInTheDocument();
    await user.click(trigger);

    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track-menu.open' },
      { action: 'library-browse.track-menu.open' },
    ]);
  });
});
