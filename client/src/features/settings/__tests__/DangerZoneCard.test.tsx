import React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { makeWrapper } from '@testing/makeWrapper';
import { act, render, screen, fireEvent, waitFor, within } from '@testing-library/react-native';
import { signInTestUser } from '@testing/signInTestUser';

import { ApiError } from '@shared/apiClient';
import { asTrackId } from '@shared/catalog';
import { useSignOut, type SignOutResult } from '@shared/auth';
import { TestServices } from '@testing/testServices';
import { testOffline } from '@testing/fakes/offline/testOffline';

import { useRemoveDownloads } from '@features/settings/view/useDownloads';
import { downloadStats } from '@features/settings/core/downloadStatsModel';
import { DangerZoneCard } from '@features/settings/view/DangerZoneCard';
import { partialOf, rawSession } from '@testing/typedDoubles';
import type { ClearHistoryState } from '@features/settings/core/dangerZoneActions';
import { scriptedAuth, type ScriptedAuth, type SignOutOutcome } from '@testing/scriptedAuth';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';

const { pinnedStore } = testOffline;

const { __http } = require('@testing/doubles/fetch.js');

beforeEach(async () => {
  await signInTestUser();
  __http.replyAll({ status: 202 });
});

function usageOf(count: number, bytes: number) {
  const ready = partialOf<Parameters<typeof downloadStats>[0]>(
    Object.fromEntries(
      Array.from({ length: count }, (_, i) => [`t${i}`, { trackId: `t${i}`, status: 'ready' }]),
    ),
  );
  return downloadStats(ready, bytes).usage;
}

function makeProps(
  over: {
    downloadCount?: number;
    downloadBytes?: number;
    signOutState?: SignOutResult;
    clearHistory?: Partial<ClearHistoryState>;
  } = {},
) {
  const downloadCount = over.downloadCount ?? 3;
  const downloadBytes = over.downloadBytes ?? 12 * 1024 ** 2;
  return {
    downloads: {
      stats: {
        downloadCount,
        downloadBytes,
        downloadSize: '12 MB',
        usage: usageOf(downloadCount, downloadBytes),
        usageLabel: '',
        usageDetail: undefined,
      },
      unpinAll: jest.fn(),
    },
    signOutState: over.signOutState ?? { status: 'idle' },
    clearHistory: {
      mutate: jest.fn(),
      isPending: false,
      isError: false,
      isSuccess: false,
      error: undefined,
      ...over.clearHistory,
    } satisfies ClearHistoryState,
    signOut: jest.fn().mockResolvedValue(undefined),
  };
}

const isVisible = (testID: string): boolean => screen.queryByTestId(testID) !== null;

const CONFIRMS = [
  'settings-confirm-remove-downloads',
  'settings-confirm-clear-history',
  'settings-confirm-sign-out',
];

describe('DangerZoneCard', () => {
  it('renders every confirm closed until a row is pressed', () => {
    render(<DangerZoneCard {...makeProps()} />);
    for (const id of CONFIRMS) expect(isVisible(id)).toBe(false);
  });

  it('remove downloads: opens its own confirm with the count copy and calls unpinAll', () => {
    const props = makeProps();
    render(<DangerZoneCard {...props} />);

    expect(screen.getByText('Frees 12 MB · tracks stay in your library')).toBeTruthy();
    fireEvent.press(screen.getByTestId('settings-remove-downloads'));

    expect(isVisible('settings-confirm-remove-downloads')).toBe(true);
    expect(isVisible('settings-confirm-clear-history')).toBe(false);
    expect(isVisible('settings-confirm-sign-out')).toBe(false);
    expect(screen.getByText('Remove all downloads?')).toBeTruthy();
    expect(
      screen.getByText(
        '3 tracks (12 MB) will be deleted from this device. They stay in your library and can be downloaded again.',
      ),
    ).toBeTruthy();

    fireEvent.press(screen.getByTestId('settings-confirm-remove-downloads-confirm'));

    expect(props.downloads.unpinAll).toHaveBeenCalledTimes(1);
    expect(props.clearHistory.mutate).not.toHaveBeenCalled();
    expect(props.signOut).not.toHaveBeenCalled();
    expect(isVisible('settings-confirm-remove-downloads')).toBe(false);
  });

  it('clear history: opens its own confirm and calls clearHistory.mutate', () => {
    const props = makeProps();
    render(<DangerZoneCard {...props} />);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));

    expect(isVisible('settings-confirm-clear-history')).toBe(true);
    expect(screen.getByText('Clear search history?')).toBeTruthy();
    expect(
      screen.getByText('Your recent searches will be deleted from this device and the server.'),
    ).toBeTruthy();

    fireEvent.press(screen.getByTestId('settings-confirm-clear-history-confirm'));

    expect(props.clearHistory.mutate).toHaveBeenCalledTimes(1);
    expect(props.downloads.unpinAll).not.toHaveBeenCalled();
    expect(props.signOut).not.toHaveBeenCalled();
    expect(isVisible('settings-confirm-clear-history')).toBe(false);
  });

  it('sign out: opens its own confirm and calls signOut', () => {
    const props = makeProps();
    render(<DangerZoneCard {...props} />);

    fireEvent.press(screen.getByTestId('settings-sign-out'));

    expect(isVisible('settings-confirm-sign-out')).toBe(true);
    expect(screen.getByText('Sign out?')).toBeTruthy();
    expect(
      screen.getByText('Your library stays on the server. Downloads on this device are removed.'),
    ).toBeTruthy();

    fireEvent.press(screen.getByTestId('settings-confirm-sign-out-confirm'));

    expect(props.signOut).toHaveBeenCalledTimes(1);
    expect(props.downloads.unpinAll).not.toHaveBeenCalled();
    expect(props.clearHistory.mutate).not.toHaveBeenCalled();
    expect(isVisible('settings-confirm-sign-out')).toBe(false);
  });

  it('hides the remove-downloads row when nothing is downloaded', () => {
    render(<DangerZoneCard {...makeProps({ downloadCount: 0, downloadBytes: 0 })} />);
    expect(screen.queryByTestId('settings-remove-downloads')).toBeNull();
    expect(screen.getByTestId('settings-clear-search-history')).toBeTruthy();
  });

  it('keeps the remove-downloads row when no track is ready but leftover bytes remain', () => {
    render(<DangerZoneCard {...makeProps({ downloadCount: 0 })} />);
    expect(screen.getByTestId('settings-remove-downloads')).toBeTruthy();
  });

  it('keeps an open downloads confirm mounted when the downloads run out', () => {
    const props = makeProps();
    const { rerender } = render(<DangerZoneCard {...props} />);
    fireEvent.press(screen.getByTestId('settings-remove-downloads'));

    rerender(
      <DangerZoneCard
        {...props}
        downloads={{
          ...props.downloads,
          stats: { ...props.downloads.stats, downloadCount: 0, downloadBytes: 0, usage: 'none' },
        }}
      />,
    );

    expect(screen.queryByTestId('settings-remove-downloads')).toBeNull();
    expect(isVisible('settings-confirm-remove-downloads')).toBe(true);
    fireEvent.press(screen.getByTestId('settings-confirm-remove-downloads-confirm'));
    expect(props.downloads.unpinAll).toHaveBeenCalledTimes(1);
  });

  it('disables rows while their mutation is pending and shows Cleared on success', () => {
    const props = makeProps({
      signOutState: { status: 'loading' },
      clearHistory: { isPending: true, isSuccess: true },
    });
    render(<DangerZoneCard {...props} />);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    fireEvent.press(screen.getByTestId('settings-sign-out'));

    expect(isVisible('settings-confirm-clear-history')).toBe(false);
    expect(isVisible('settings-confirm-sign-out')).toBe(false);
    expect(screen.getByText('Cleared')).toBeTruthy();
  });
});

describe('DangerZoneCard sign-out failure', () => {
  const unreachableAuthServer = {
    name: 'AuthRetryableFetchError',
    message: 'Network request failed',
    status: 0,
  };
  const refusedSession = { name: 'AuthApiError', message: 'invalid_grant', status: 401 };
  const brokenAuthServer = { name: 'AuthApiError', message: 'unexpected_failure', status: 503 };

  const clearHistory: ClearHistoryState = {
    mutate: jest.fn(),
    isPending: false,
    isSuccess: false,
    isError: false,
    error: undefined,
  };

  function Harness(): React.ReactElement {
    const { state, signOut } = useSignOut();
    return (
      <DangerZoneCard
        downloads={{
          stats: {
            downloadCount: 0,
            downloadBytes: 0,
            downloadSize: '0 B',
            usage: 'none',
            usageLabel: 'No downloads on this device',
            usageDetail: undefined,
          },
          unpinAll: jest.fn(),
        }}
        signOutState={state}
        clearHistory={clearHistory}
        signOut={signOut}
      />
    );
  }

  function renderCard(): void {
    render(
      <TestServices auth={auth.appAuth}>
        <QueryClientProvider client={new QueryClient()}>
          <Harness />
        </QueryClientProvider>
      </TestServices>,
    );
  }

  function confirmSignOut(): void {
    fireEvent.press(screen.getByTestId('settings-sign-out'));
    fireEvent.press(screen.getByTestId('settings-confirm-sign-out-confirm'));
  }

  let logs: RecordedLogs;
  let outcome: SignOutOutcome;
  let signOutCalls: number;
  let auth: ScriptedAuth;

  beforeEach(async () => {
    signOutCalls = 0;
    outcome = () => ({ error: null });
    auth = scriptedAuth(rawSession({ access_token: 'tok' }), () => {
      signOutCalls += 1;
      return outcome();
    });
    logs = recordLogs();
  });

  it.each([
    [
      'the auth server cannot be reached',
      () => {
        outcome = () => ({ error: unreachableAuthServer });
      },
      'Check your connection and try again.',
      { failure: 'transport' },
    ],
    [
      'the session is already refused',
      () => {
        outcome = () => ({ error: refusedSession });
      },
      'Your session has expired. Sign in again, then retry.',
      { status: 401 },
    ],
    [
      'the auth server is broken',
      () => {
        outcome = () => ({ error: brokenAuthServer });
      },
      'Something went wrong on our end. Please try again.',
      { status: 503 },
    ],
    [
      'signOut() throws something unrecognised',
      () => {
        outcome = () => {
          throw new Error('boom');
        };
      },
      'Something went wrong. Please try again.',
      { failure: 'unknown' },
    ],
  ] as const)(
    'shows Failed with copy for the cause and logs it when %s',
    async (_label, arrange, expectedDetail, expectedLogFields) => {
      arrange();
      renderCard();
      expect(screen.queryByText('Failed')).toBeNull();

      confirmSignOut();

      expect(await screen.findByText('Failed')).toBeTruthy();
      expect(screen.getByText(expectedDetail)).toBeTruthy();
      expect(logs.warnings).toContainEqual(['[auth] sign out failed', expectedLogFields]);
    },
  );

  it('keeps the auth server message out of the logged line', async () => {
    outcome = () => ({ error: refusedSession });
    renderCard();

    confirmSignOut();

    expect(await screen.findByText('Failed')).toBeTruthy();
    expect(logs.warnings).toHaveLength(1);
    expect(JSON.stringify(logs.warnings)).not.toContain('invalid_grant');
  });

  it('leaves the row usable so the user can retry after a failure', async () => {
    outcome = () => {
      throw new Error('network request failed');
    };
    renderCard();

    confirmSignOut();

    expect(await screen.findByText('Failed')).toBeTruthy();
    fireEvent.press(screen.getByTestId('settings-sign-out'));
    expect(screen.queryByTestId('settings-confirm-sign-out')).not.toBeNull();
  });

  it('shows no failure state and logs nothing when sign-out succeeds', async () => {
    outcome = () => ({ error: null });
    renderCard();

    confirmSignOut();

    await waitFor(() => expect(signOutCalls).toBe(1));
    await waitFor(() => expect(screen.getByTestId('settings-sign-out')).toBeTruthy());
    expect(screen.queryByText('Failed')).toBeNull();
    expect(logs.warnings).toEqual([]);
  });
});

describe('DangerZoneCard probe: rows across download usage, outcomes and mutation states', () => {
  const rowOf = (testID: string) => within(screen.getByTestId(testID));

  it('marks the downloads row Failed with retry copy after a partial removal', () => {
    const props = makeProps();
    render(
      <DangerZoneCard {...props} downloads={{ ...props.downloads, lastUnpinAll: 'partial' }} />,
    );

    expect(rowOf('settings-remove-downloads').getByText('Failed')).toBeTruthy();
    expect(
      rowOf('settings-remove-downloads').getByText(
        "Some downloads couldn't be removed — try again.",
      ),
    ).toBeTruthy();
    expect(rowOf('settings-clear-search-history').queryByText('Failed')).toBeNull();
    expect(rowOf('settings-sign-out').queryByText('Failed')).toBeNull();
  });

  it('keeps a partially failed downloads row pressable so the user can retry', () => {
    const props = makeProps();
    render(
      <DangerZoneCard {...props} downloads={{ ...props.downloads, lastUnpinAll: 'partial' }} />,
    );

    fireEvent.press(screen.getByTestId('settings-remove-downloads'));
    fireEvent.press(screen.getByTestId('settings-confirm-remove-downloads-confirm'));

    expect(props.downloads.unpinAll).toHaveBeenCalledTimes(1);
  });

  it('shows the partial-removal failure on a row holding only leftover files', () => {
    const props = makeProps({ downloadCount: 0 });
    render(
      <DangerZoneCard {...props} downloads={{ ...props.downloads, lastUnpinAll: 'partial' }} />,
    );

    expect(rowOf('settings-remove-downloads').getByText('Failed')).toBeTruthy();
  });

  it('shows no status on the downloads row after every file was removed', () => {
    const props = makeProps();
    render(
      <DangerZoneCard {...props} downloads={{ ...props.downloads, lastUnpinAll: 'all-removed' }} />,
    );

    expect(screen.queryByText('Failed')).toBeNull();
    expect(screen.getByText('Frees 12 MB · tracks stay in your library')).toBeTruthy();
  });

  it('asks to delete leftover files, not tracks, when only leftover bytes remain', () => {
    const props = makeProps({ downloadCount: 0 });
    render(<DangerZoneCard {...props} />);

    fireEvent.press(screen.getByTestId('settings-remove-downloads'));

    expect(
      screen.getByText('Leftover download files (12 MB) will be deleted from this device.'),
    ).toBeTruthy();
    fireEvent.press(screen.getByTestId('settings-confirm-remove-downloads-confirm'));
    expect(props.downloads.unpinAll).toHaveBeenCalledTimes(1);
  });

  it('keeps the downloads row for ready tracks that report zero bytes', () => {
    render(<DangerZoneCard {...makeProps({ downloadCount: 2, downloadBytes: 0 })} />);

    expect(screen.getByTestId('settings-remove-downloads')).toBeTruthy();
  });

  it('closes each confirm on Cancel without running its action', () => {
    const props = makeProps();
    render(<DangerZoneCard {...props} />);

    for (const [row, confirm] of [
      ['settings-remove-downloads', 'settings-confirm-remove-downloads'],
      ['settings-clear-search-history', 'settings-confirm-clear-history'],
      ['settings-sign-out', 'settings-confirm-sign-out'],
    ] as const) {
      fireEvent.press(screen.getByTestId(row));
      expect(isVisible(confirm)).toBe(true);
      fireEvent.press(screen.getByText('Cancel'));
      expect(isVisible(confirm)).toBe(false);
    }

    expect(props.downloads.unpinAll).not.toHaveBeenCalled();
    expect(props.clearHistory.mutate).not.toHaveBeenCalled();
    expect(props.signOut).not.toHaveBeenCalled();
  });

  it('disables only the clear-history row while its clear is pending', () => {
    render(<DangerZoneCard {...makeProps({ clearHistory: { isPending: true } })} />);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    expect(isVisible('settings-confirm-clear-history')).toBe(false);
    expect(screen.queryByText('Cleared')).toBeNull();
    expect(screen.queryByText('Failed')).toBeNull();

    fireEvent.press(screen.getByTestId('settings-sign-out'));
    expect(isVisible('settings-confirm-sign-out')).toBe(true);
  });

  it('disables only the sign-out row while sign-out is in flight', () => {
    render(<DangerZoneCard {...makeProps({ signOutState: { status: 'loading' } })} />);

    fireEvent.press(screen.getByTestId('settings-sign-out'));
    expect(isVisible('settings-confirm-sign-out')).toBe(false);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    expect(isVisible('settings-confirm-clear-history')).toBe(true);
  });

  it.each([
    [
      'a refused session',
      new ApiError(401, 'unauthorized'),
      'Your session has expired. Sign in again, then retry.',
    ],
    ['an unrecognised error', new Error('boom'), 'Something went wrong. Please try again.'],
  ])(
    'marks only the clear-history row Failed with copy for %s and leaves it retryable',
    (_label, error, copy) => {
      const props = makeProps({ clearHistory: { isError: true, error } });
      render(<DangerZoneCard {...props} />);

      expect(rowOf('settings-clear-search-history').getByText('Failed')).toBeTruthy();
      expect(rowOf('settings-clear-search-history').getByText(copy)).toBeTruthy();
      expect(rowOf('settings-clear-search-history').queryByText('Cleared')).toBeNull();
      expect(rowOf('settings-sign-out').queryByText('Failed')).toBeNull();

      fireEvent.press(screen.getByTestId('settings-clear-search-history'));
      fireEvent.press(screen.getByTestId('settings-confirm-clear-history-confirm'));
      expect(props.clearHistory.mutate).toHaveBeenCalledTimes(1);
    },
  );

  it('shows Cleared on a finished clear with no failure copy', () => {
    render(<DangerZoneCard {...makeProps({ clearHistory: { isSuccess: true } })} />);

    expect(rowOf('settings-clear-search-history').getByText('Cleared')).toBeTruthy();
    expect(screen.queryByText('Failed')).toBeNull();
  });

  it('marks only the sign-out row Failed when handed a failed sign-out state', () => {
    const props = makeProps({
      signOutState: { status: 'error', error: new ApiError(503, 'unavailable') },
    });
    render(<DangerZoneCard {...props} />);

    expect(rowOf('settings-sign-out').getByText('Failed')).toBeTruthy();
    expect(
      rowOf('settings-sign-out').getByText('Something went wrong on our end. Please try again.'),
    ).toBeTruthy();
    expect(rowOf('settings-clear-search-history').queryByText('Failed')).toBeNull();
    expect(rowOf('settings-remove-downloads').queryByText('Failed')).toBeNull();
  });
});

describe('DangerZoneCard downloads row after a stale partial removal', () => {
  it('shows no Failed status once a new download is pinned', () => {
    const props = makeProps();
    function Connected() {
      const downloads = useRemoveDownloads(props.downloads.stats);
      return <DangerZoneCard {...props} downloads={downloads} />;
    }
    pinnedStore.setState({ lastUnpinAll: 'partial' });
    render(<Connected />, { wrapper: makeWrapper(new QueryClient()) });
    expect(screen.getByText('Failed')).toBeTruthy();

    act(() => {
      pinnedStore.getState().pin(asTrackId('fresh-track'));
    });

    expect(screen.queryByText('Failed')).toBeNull();
  });
});

describe('DangerZoneCard icons', () => {
  const ICONS = ['settings-icon-trash', 'settings-icon-eraser', 'settings-icon-log-out'];
  function iconsIn(testID: string): string[] {
    return ICONS.filter(
      (icon) => within(screen.getByTestId(testID)).queryAllByTestId(icon).length > 0,
    );
  }

  it.each([
    [
      'downloads',
      'settings-remove-downloads',
      'settings-confirm-remove-downloads',
      'settings-icon-trash',
    ],
    [
      'history',
      'settings-clear-search-history',
      'settings-confirm-clear-history',
      'settings-icon-eraser',
    ],
    ['sign-out', 'settings-sign-out', 'settings-confirm-sign-out', 'settings-icon-log-out'],
  ] as const)('%s row and its confirm modal render their own icon', (_key, row, confirm, icon) => {
    render(<DangerZoneCard {...makeProps()} />);
    expect(iconsIn(row)).toEqual([icon]);
    fireEvent.press(screen.getByTestId(row));
    expect(iconsIn(confirm)).toEqual([icon]);
  });

  it('keeps Eraser on the history row when the downloads row is hidden', () => {
    render(<DangerZoneCard {...makeProps({ downloadCount: 0, downloadBytes: 0 })} />);
    expect(screen.queryByTestId('settings-remove-downloads')).toBeNull();
    expect(iconsIn('settings-clear-search-history')).toEqual(['settings-icon-eraser']);
    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    expect(iconsIn('settings-confirm-clear-history')).toEqual(['settings-icon-eraser']);
  });
});
