import type { TextTone } from '@shared/ui';
import { tracksLabel, LEFTOVER_FILES_LABEL } from '@features/settings/core/downloadStatsModel';
import { describeError } from '@shared/failure';
import type { RemoveDownloads } from '@features/settings/core/removeDownloads';

export type DangerZoneActionKey = 'downloads' | 'history';

export interface ClearHistoryState {
  isPending: boolean;
  isError: boolean;
  isSuccess: boolean;
  error: unknown;
  mutate: () => void;
}

export interface DangerZoneAction {
  key: DangerZoneActionKey;
  row: {
    testID: string;
    label: string;
    detail?: string;
    disabled?: boolean;
    status?: { label: string; tone: Extract<TextTone, 'success' | 'danger'> };
    hidden?: boolean;
  };
  confirm: {
    testID: string;
    title: string;
    body: string;
    confirmLabel: string;
    onConfirm: () => void;
  };
}

function removeDownloadsBody(downloadCount: number, downloadSize: string): string {
  if (downloadCount === 0) {
    return `${LEFTOVER_FILES_LABEL} (${downloadSize}) will be deleted from this device.`;
  }
  return `${tracksLabel(downloadCount)} (${downloadSize}) will be deleted from this device. They stay in your library and can be downloaded again.`;
}

function failedOutcome(detail: string): Pick<DangerZoneAction['row'], 'detail' | 'status'> {
  return { detail, status: { label: 'Failed', tone: 'danger' } };
}

function removeDownloadsOutcome(
  lastUnpinAll: RemoveDownloads['lastUnpinAll'],
): Pick<DangerZoneAction['row'], 'detail' | 'status'> {
  if (lastUnpinAll !== 'partial') return {};
  return failedOutcome("Some downloads couldn't be removed — try again.");
}

function removeDownloadsRow(downloads: RemoveDownloads): DangerZoneAction['row'] {
  const { stats, lastUnpinAll } = downloads;
  return {
    testID: 'settings-remove-downloads',
    label: 'Remove all downloads',
    detail: `Frees ${stats.downloadSize} · tracks stay in your library`,
    hidden: stats.usage === 'none',
    ...removeDownloadsOutcome(lastUnpinAll),
  };
}

function removeDownloadsConfirm(downloads: RemoveDownloads): DangerZoneAction['confirm'] {
  const { stats, unpinAll } = downloads;
  return {
    testID: 'settings-confirm-remove-downloads',
    title: 'Remove all downloads?',
    body: removeDownloadsBody(stats.downloadCount, stats.downloadSize),
    confirmLabel: 'Remove',
    onConfirm: unpinAll,
  };
}

function removeDownloadsAction(downloads: RemoveDownloads): DangerZoneAction {
  return {
    key: 'downloads',
    row: removeDownloadsRow(downloads),
    confirm: removeDownloadsConfirm(downloads),
  };
}

function clearHistoryOutcome(
  clearHistory: ClearHistoryState,
): Pick<DangerZoneAction['row'], 'detail' | 'status'> | undefined {
  if (clearHistory.isError) return failedOutcome(describeError(clearHistory.error).body);
  return clearHistory.isSuccess ? { status: { label: 'Cleared', tone: 'success' } } : undefined;
}

function clearHistoryRow(clearHistory: ClearHistoryState): DangerZoneAction['row'] {
  return {
    testID: 'settings-clear-search-history',
    label: 'Clear search history',
    disabled: clearHistory.isPending,
    ...clearHistoryOutcome(clearHistory),
  };
}

function clearHistoryConfirm(clearHistory: ClearHistoryState): DangerZoneAction['confirm'] {
  return {
    testID: 'settings-confirm-clear-history',
    title: 'Clear search history?',
    body: 'Your recent searches will be deleted from this device and the server.',
    confirmLabel: 'Clear',
    onConfirm: () => clearHistory.mutate(),
  };
}

function clearSearchHistoryAction(clearHistory: ClearHistoryState): DangerZoneAction {
  return {
    key: 'history',
    row: clearHistoryRow(clearHistory),
    confirm: clearHistoryConfirm(clearHistory),
  };
}

export interface DangerZoneActionsOptions {
  downloads: RemoveDownloads;
  clearHistory: ClearHistoryState;
}

export function buildDangerZoneActions(opts: DangerZoneActionsOptions): DangerZoneAction[] {
  return [removeDownloadsAction(opts.downloads), clearSearchHistoryAction(opts.clearHistory)];
}
