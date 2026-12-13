import type { BackfillPage, SettingsPort } from '@features/settings';
import { SettingsProvider, SettingsScreen } from '@features/settings';
import {
  createDevicePrefs,
  createLocalPrefsStorage,
  DevicePrefsProvider,
} from '@shared/devicePrefs';
import { ApiError, NetworkFailure } from '@shared/failure';
import type { ClientEvent } from '@shared/telemetry';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import { MapStorage } from '@testing/mapStorage';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { act, fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const SHORTCUTS_HINT =
  'Single keys such as K, N, P, J, L, S, R, Q and the space bar control the player. Turn them off if they get in the way of speech input or a screen reader. Saved on this browser only.';
const STATUS_COOLDOWN = 429;
const STATUS_SERVER = 503;
const ONE_PAGE: BackfillPage = {
  scanned: 40,
  updated: 6,
  failed: 0,
  truncated: false,
  nextOffset: 40,
};

interface Calls {
  backfills: number[];
  clears: number;
  libraryChanged: number;
  historyCleared: number;
}

interface Harness {
  calls: Calls;
  browser: MapStorage;
  root: HTMLElement;
  events: readonly ClientEvent[];
  user: ReturnType<typeof userEvent.setup>;
}

type PortPatch = (calls: Calls) => Partial<SettingsPort>;

function noPatch(): Partial<SettingsPort> {
  return {};
}

function renderSettings(patch: PortPatch = noPatch, held: MapStorage = new MapStorage()) {
  const recorded = recordingTelemetry();
  const calls: Calls = { backfills: [], clears: 0, libraryChanged: 0, historyCleared: 0 };
  const settings: SettingsPort = {
    backfillFeatured: (offset) => {
      calls.backfills.push(offset);
      return Promise.resolve(ONE_PAGE);
    },
    clearSearchHistory: () => {
      calls.clears += 1;
      return Promise.resolve();
    },
    ...patch(calls),
  };
  const root = document.createElement('html');
  const prefs = createDevicePrefs({
    storage: createLocalPrefsStorage(() => held),
    theme: {
      show: (theme) => {
        if (theme === 'system') delete root.dataset.theme;
        else root.dataset.theme = theme;
      },
    },
  });
  render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}
      >
        <DevicePrefsProvider store={prefs}>
          <SettingsProvider
            ports={{
              settings,
              libraryChanged: () => {
                calls.libraryChanged += 1;
              },
              historyCleared: () => {
                calls.historyCleared += 1;
              },
            }}
          >
            <SettingsScreen
              email="ada@example.com"
              signOut={(confirmed) => (
                <button type="button" onClick={confirmed}>
                  Sign out
                </button>
              )}
            />
          </SettingsProvider>
        </DevicePrefsProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  const harness: Harness = {
    calls,
    browser: held,
    root,
    events: recorded.events,
    user: userEvent.setup(),
  };
  return harness;
}

describe('the settings screen', () => {
  it('a11y: the settings screen has no axe violations', async () => {
    renderSettings();
    await screen.findByRole('heading', { name: 'Settings' });

    await expectAccessible();
  });

  it('[settings.sign-out.tap] shows the account email and the sign-out button it was handed, and notes a tap', async () => {
    const { user, events } = renderSettings();
    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    expect(events).toContainEqual(
      expect.objectContaining({ payload: { action: 'settings.sign-out.tap' } }),
    );
  });

  it('shows the account email and the sign-out button it was handed', () => {
    renderSettings();

    expect(screen.getByRole('heading', { name: 'Settings' })).toBeVisible();
    expect(screen.getByText('ada@example.com')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Sign out' })).toBeVisible();
  });

  it('says there is no account when the session has no email', () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <DevicePrefsProvider
          store={createDevicePrefs({
            storage: createLocalPrefsStorage(() => new MapStorage()),
            theme: { show: () => undefined },
          })}
        >
          <SettingsProvider
            ports={{
              settings: {
                backfillFeatured: () => Promise.resolve(ONE_PAGE),
                clearSearchHistory: () => Promise.resolve(),
              },
              libraryChanged: () => undefined,
              historyCleared: () => undefined,
            }}
          >
            <SettingsScreen email={undefined} signOut={() => null} />
          </SettingsProvider>
        </DevicePrefsProvider>
      </QueryClientProvider>,
    );

    expect(screen.getByText('Not signed in')).toBeVisible();
  });
});

describe('the theme', () => {
  it('[settings.theme.pick] follows the device until the person picks one, then keeps the pick on this browser only', async () => {
    const { user, browser, root, events } = renderSettings();
    expect(screen.getByRole('radio', { name: 'Match my device' })).toBeChecked();

    await user.click(screen.getByRole('radio', { name: 'Dark' }));

    expect(screen.getByRole('radio', { name: 'Dark' })).toBeChecked();
    expect(root.dataset.theme).toBe('dark');
    expect(browser.getItem('altune-device-theme')).toBe('dark');
    expect(events).toContainEqual(
      expect.objectContaining({
        type: 'action_performed',
        payload: { action: 'settings.theme.pick' },
      }),
    );
  });

  it('starts on the stored theme', () => {
    const held = new MapStorage();
    held.setItem('altune-device-theme', 'light');

    renderSettings(noPatch, held);

    expect(screen.getByRole('radio', { name: 'Light' })).toBeChecked();
  });
});

describe('the keyboard shortcuts switch', () => {
  it('is on by default and turns off and on, remembered on this browser', async () => {
    const { user, browser } = renderSettings();
    const toggle = screen.getByRole('checkbox', { name: 'Player keyboard shortcuts' });
    expect(toggle).toBeChecked();

    await user.click(toggle);
    expect(toggle).not.toBeChecked();
    expect(browser.getItem('altune-device-shortcuts')).toBe('off');

    await user.click(toggle);
    expect(toggle).toBeChecked();
    expect(browser.getItem('altune-device-shortcuts')).toBe('on');
  });

  it('describes what it switches for a screen reader', () => {
    renderSettings();

    expect(
      screen.getByRole('checkbox', { name: 'Player keyboard shortcuts' }),
    ).toHaveAccessibleDescription(SHORTCUTS_HINT);
  });
});

describe('resolving featured artists', () => {
  it('[settings.backfill.run] runs the backfill, says what it did and refreshes the library', async () => {
    const { user, calls, events } = renderSettings();

    await user.click(screen.getByRole('button', { name: 'Resolve featured artists' }));

    expect(await screen.findByText('Updated 6 of 40 songs.')).toBeVisible();
    expect(events.map((event) => event.type)).toEqual(['backfill_tapped', 'backfill_finished']);
    expect(events[1]).toMatchObject({ payload: { outcome: 'done', updated: 6, scanned: 40 } });
    expect(calls.backfills).toEqual([0]);
    expect(calls.libraryChanged).toBe(1);
  });

  it('says how many songs could not be resolved when the server counted failures', async () => {
    const { user } = renderSettings(() => ({
      backfillFeatured: () => Promise.resolve({ ...ONE_PAGE, failed: 4 }),
    }));

    await user.click(screen.getByRole('button', { name: 'Resolve featured artists' }));

    expect(
      await screen.findByText('Updated 6 of 40 songs. 4 could not be resolved.'),
    ).toBeVisible();
  });

  it('cannot run twice while it is running', async () => {
    const page = deferred<BackfillPage>();
    const { user, calls } = renderSettings((seen) => ({
      backfillFeatured: (offset) => {
        seen.backfills.push(offset);
        return page.promise;
      },
    }));
    await user.click(screen.getByRole('button', { name: 'Resolve featured artists' }));

    const running = screen.getByRole('button', { name: 'Resolving…' });
    expect(running).toBeDisabled();
    await user.click(running);
    page.resolve(ONE_PAGE);

    expect(await screen.findByText('Updated 6 of 40 songs.')).toBeVisible();
    expect(calls.backfills).toHaveLength(1);
  });

  it('sends one request and one event for two clicks in the same moment', async () => {
    const page = deferred<BackfillPage>();
    const { calls, events } = renderSettings((seen) => ({
      backfillFeatured: (offset) => {
        seen.backfills.push(offset);
        return page.promise;
      },
    }));
    const button = screen.getByRole('button', { name: 'Resolve featured artists' });

    act(() => {
      fireEvent.click(button);
      fireEvent.click(button);
    });
    page.resolve(ONE_PAGE);

    expect(await screen.findByText('Updated 6 of 40 songs.')).toBeVisible();
    expect(calls.backfills).toHaveLength(1);
    expect(events.filter((event) => event.type === 'backfill_tapped')).toHaveLength(1);
  });

  it('says the server is cooling down and lets the person try again', async () => {
    let attempt = 0;
    const { user } = renderSettings(() => ({
      backfillFeatured: () => {
        attempt += 1;
        return attempt === 1
          ? Promise.reject(
              new ApiError(STATUS_COOLDOWN, 'cooling', 'library.backfill_cooling_down'),
            )
          : Promise.resolve(ONE_PAGE);
      },
    }));
    await user.click(screen.getByRole('button', { name: 'Resolve featured artists' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't resolve featured artists. Too many requests. Wait a moment. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Resolve featured artists' }));

    expect(await screen.findByText('Updated 6 of 40 songs.')).toBeVisible();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('says it timed out and does not refresh the library', async () => {
    const { user, calls } = renderSettings(() => ({
      backfillFeatured: () => Promise.reject(new NetworkFailure('timeout', 'too slow')),
    }));

    await user.click(screen.getByRole('button', { name: 'Resolve featured artists' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The server took too long to answer.',
    );
    expect(calls.libraryChanged).toBe(0);
  });
});

describe('clearing the search history', () => {
  it('[settings.clear-history.open] records the tap that opens the confirm dialog', async () => {
    const { user, events } = renderSettings();

    await user.click(screen.getByRole('button', { name: 'Clear search history' }));

    expect(screen.getByRole('dialog', { name: 'Clear search history?' })).toBeVisible();
    expect(events).toEqual([
      expect.objectContaining({ payload: { action: 'settings.clear-history.open' } }),
    ]);
  });

  it('[settings.clear-history.cancel] asks first and does nothing when the person cancels', async () => {
    const { user, calls, events } = renderSettings();

    await user.click(screen.getByRole('button', { name: 'Clear search history' }));
    const dialog = screen.getByRole('dialog', { name: 'Clear search history?' });
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(calls.clears).toBe(0);
    expect(events.map((event) => event.payload?.action)).toContain('settings.clear-history.cancel');
  });

  it('[settings.history.clear] [settings.clear-history.confirm] clears once confirmed, closes the dialog and says so', async () => {
    const { user, calls, events } = renderSettings();
    await user.click(screen.getByRole('button', { name: 'Clear search history' }));

    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Clear' }));

    expect(await screen.findByText('Search history cleared.')).toBeVisible();
    expect(events.map((event) => event.type)).toEqual([
      'action_performed',
      'action_performed',
      'clear_history_confirmed',
      'history_clear_finished',
    ]);
    expect(events[1]).toMatchObject({ payload: { action: 'settings.clear-history.confirm' } });
    expect(events[3]).toMatchObject({ payload: { outcome: 'cleared' } });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(calls.clears).toBe(1);
    expect(calls.historyCleared).toBe(1);
  });

  it('keeps the dialog open with the reason when the server refuses, and retries', async () => {
    let attempt = 0;
    const { user, calls } = renderSettings(() => ({
      clearSearchHistory: () => {
        attempt += 1;
        return attempt === 1
          ? Promise.reject(new ApiError(STATUS_SERVER, 'down', undefined))
          : Promise.resolve();
      },
    }));
    await user.click(screen.getByRole('button', { name: 'Clear search history' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Clear' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't clear your search history. The server had a problem. Try again.",
    );
    expect(screen.getByRole('dialog')).toBeVisible();
    expect(calls.historyCleared).toBe(0);
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Clear' }));

    expect(await screen.findByText('Search history cleared.')).toBeVisible();
    expect(calls.historyCleared).toBe(1);
  });

  it('does not show a stale failure after the person cancels and asks again', async () => {
    const { user } = renderSettings(() => ({
      clearSearchHistory: () => Promise.reject(new NetworkFailure('unreachable', 'offline')),
    }));
    await user.click(screen.getByRole('button', { name: 'Clear search history' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Clear' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('You seem to be offline.');

    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    await user.click(screen.getByRole('button', { name: 'Clear search history' }));

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});
