import { QueryClient } from '@tanstack/react-query';
import { makeWrapper } from '@testing/makeWrapper';
import { act, render, screen, fireEvent, within } from '@testing-library/react-native';
import { View } from 'react-native';
import { signInTestUser } from '@testing/signInTestUser';

import { ApiError } from '@shared/apiClient';
import { asTrackId } from '@shared/catalog';
import { testOffline } from '@testing/fakes/offline/testOffline';

import { useRemoveDownloads } from '@features/settings/view/useDownloads';
import { downloadStats } from '@features/settings/core/downloadStatsModel';
import { DangerZoneCard, type AccountDangerAction } from '@features/settings/view/DangerZoneCard';
import { partialOf } from '@testing/typedDoubles';
import type { ClearHistoryState } from '@features/settings/core/dangerZoneActions';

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

const ACCOUNT_ROW = 'account-action-row';
const ACCOUNT_CONFIRM = 'account-action-confirm';
const ACCOUNT_ICON = 'account-action-icon';

function AccountIcon() {
  return <View testID={ACCOUNT_ICON} />;
}

const DEFAULT_DOWNLOAD_COUNT = 3;
const DEFAULT_DOWNLOAD_BYTES = 12_582_912;
const UNAUTHORIZED_STATUS = 401;

interface PropsOverrides {
  downloadCount?: number;
  downloadBytes?: number;
  accountRow?: Partial<AccountDangerAction['row']>;
  clearHistory?: Partial<ClearHistoryState>;
}

function makeProps(over: PropsOverrides = {}) {
  const downloadCount = over.downloadCount ?? DEFAULT_DOWNLOAD_COUNT;
  const downloadBytes = over.downloadBytes ?? DEFAULT_DOWNLOAD_BYTES;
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
    clearHistory: {
      mutate: jest.fn(),
      isPending: false,
      isError: false,
      isSuccess: false,
      error: undefined,
      ...over.clearHistory,
    } satisfies ClearHistoryState,
    accountAction: {
      key: 'account',
      row: { testID: ACCOUNT_ROW, label: 'Account action', ...over.accountRow },
      confirm: {
        testID: ACCOUNT_CONFIRM,
        title: 'Account action?',
        body: 'Runs the account action.',
        confirmLabel: 'Go',
        onConfirm: jest.fn(),
      },
      icon: AccountIcon,
    } satisfies AccountDangerAction,
  };
}

function isVisible(testID: string): boolean {
  return screen.queryByTestId(testID) !== null;
}

const CONFIRMS = [
  'settings-confirm-remove-downloads',
  'settings-confirm-clear-history',
  ACCOUNT_CONFIRM,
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
    expect(isVisible(ACCOUNT_CONFIRM)).toBe(false);
    expect(screen.getByText('Remove all downloads?')).toBeTruthy();
    expect(
      screen.getByText(
        '3 tracks (12 MB) will be deleted from this device. They stay in your library and can be downloaded again.',
      ),
    ).toBeTruthy();

    fireEvent.press(screen.getByTestId('settings-confirm-remove-downloads-confirm'));

    expect(props.downloads.unpinAll).toHaveBeenCalledTimes(1);
    expect(props.clearHistory.mutate).not.toHaveBeenCalled();
    expect(props.accountAction.confirm.onConfirm).not.toHaveBeenCalled();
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
    expect(props.accountAction.confirm.onConfirm).not.toHaveBeenCalled();
    expect(isVisible('settings-confirm-clear-history')).toBe(false);
  });

  it('account action: opens its own confirm after the settings rows and calls its onConfirm', () => {
    const props = makeProps();
    render(<DangerZoneCard {...props} />);

    fireEvent.press(screen.getByTestId(ACCOUNT_ROW));

    expect(isVisible(ACCOUNT_CONFIRM)).toBe(true);
    expect(screen.getByText('Account action?')).toBeTruthy();
    expect(screen.getByText('Runs the account action.')).toBeTruthy();

    fireEvent.press(screen.getByTestId(`${ACCOUNT_CONFIRM}-confirm`));

    expect(props.accountAction.confirm.onConfirm).toHaveBeenCalledTimes(1);
    expect(props.downloads.unpinAll).not.toHaveBeenCalled();
    expect(props.clearHistory.mutate).not.toHaveBeenCalled();
    expect(isVisible(ACCOUNT_CONFIRM)).toBe(false);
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
      accountRow: { disabled: true },
      clearHistory: { isPending: true, isSuccess: true },
    });
    render(<DangerZoneCard {...props} />);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    fireEvent.press(screen.getByTestId(ACCOUNT_ROW));

    expect(isVisible('settings-confirm-clear-history')).toBe(false);
    expect(isVisible(ACCOUNT_CONFIRM)).toBe(false);
    expect(screen.getByText('Cleared')).toBeTruthy();
  });
});

describe('DangerZoneCard probe: rows across download usage, outcomes and mutation states', () => {
  function rowOf(testID: string) {
    return within(screen.getByTestId(testID));
  }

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
    expect(rowOf(ACCOUNT_ROW).queryByText('Failed')).toBeNull();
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
      [ACCOUNT_ROW, ACCOUNT_CONFIRM],
    ] as const) {
      fireEvent.press(screen.getByTestId(row));
      expect(isVisible(confirm)).toBe(true);
      fireEvent.press(screen.getByText('Cancel'));
      expect(isVisible(confirm)).toBe(false);
    }

    expect(props.downloads.unpinAll).not.toHaveBeenCalled();
    expect(props.clearHistory.mutate).not.toHaveBeenCalled();
    expect(props.accountAction.confirm.onConfirm).not.toHaveBeenCalled();
  });

  it('disables only the clear-history row while its clear is pending', () => {
    render(<DangerZoneCard {...makeProps({ clearHistory: { isPending: true } })} />);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    expect(isVisible('settings-confirm-clear-history')).toBe(false);
    expect(screen.queryByText('Cleared')).toBeNull();
    expect(screen.queryByText('Failed')).toBeNull();

    fireEvent.press(screen.getByTestId(ACCOUNT_ROW));
    expect(isVisible(ACCOUNT_CONFIRM)).toBe(true);
  });

  it('disables only the account row when the account action says it is in flight', () => {
    render(<DangerZoneCard {...makeProps({ accountRow: { disabled: true } })} />);

    fireEvent.press(screen.getByTestId(ACCOUNT_ROW));
    expect(isVisible(ACCOUNT_CONFIRM)).toBe(false);

    fireEvent.press(screen.getByTestId('settings-clear-search-history'));
    expect(isVisible('settings-confirm-clear-history')).toBe(true);
  });

  it.each([
    [
      'a refused session',
      new ApiError(UNAUTHORIZED_STATUS, 'unauthorized'),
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
      expect(rowOf(ACCOUNT_ROW).queryByText('Failed')).toBeNull();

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

  it('shows the status the account action hands in on its row only', () => {
    const props = makeProps({
      accountRow: { detail: 'It broke', status: { label: 'Failed', tone: 'danger' } },
    });
    render(<DangerZoneCard {...props} />);

    expect(rowOf(ACCOUNT_ROW).getByText('Failed')).toBeTruthy();
    expect(rowOf(ACCOUNT_ROW).getByText('It broke')).toBeTruthy();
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
  const ICONS = ['settings-icon-trash', 'settings-icon-eraser', ACCOUNT_ICON];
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
    ['account', ACCOUNT_ROW, ACCOUNT_CONFIRM, ACCOUNT_ICON],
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
