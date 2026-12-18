import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import type { HistoryEntry } from '@features/search/core/searchQuery';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const HISTORY: readonly HistoryEntry[] = [
  { query: 'first light', executedAt: '2026-12-01T10:00:00Z' },
  { query: 'dawn', executedAt: '2026-12-01T09:00:00Z' },
];

describe('the events the history sends', () => {
  it('sends search_history_read with how many entries are left after a successful clear', async () => {
    const { telemetry, events } = recordingTelemetry();
    let kept = HISTORY;
    const user = renderSearch(
      portsWith({
        listHistory: () => Promise.resolve(kept),
        clearHistory: () => {
          kept = [];
          return Promise.resolve();
        },
      }),
      '/search',
      telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Clear history' }));

    await waitFor(() => {
      expect(events.find((event) => event.type === 'search_history_read')).toMatchObject({
        payload: { after_clear: true, reappeared: 0 },
      });
    });
  });
});
