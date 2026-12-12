import { createOutboxStorage } from '@shared/telemetry';
import type { OutboxEntry } from '@shared/telemetry/core/outbox';
import { RESULTS_SHOWN_EVENT, SCREEN_VIEW_EVENT } from '@testing/telemetryFakes';
import { describe, expect, it } from 'vitest';

const STORAGE_KEY = 'altune-telemetry-outbox';

function memory(initial: string | null = null) {
  const held = new Map<string, string>();
  if (initial !== null) held.set(STORAGE_KEY, initial);
  return {
    read: (key: string) => held.get(key) ?? null,
    write: (key: string, value: string) => {
      held.set(key, value);
    },
  };
}

const ENTRIES: readonly OutboxEntry[] = [
  { owner: 'u-1', open: false, event: SCREEN_VIEW_EVENT },
  { owner: null, open: true, event: RESULTS_SHOWN_EVENT },
];

describe('the outbox storage', () => {
  it('gives back what it was given', () => {
    const store = createOutboxStorage(memory(), { warn: () => undefined });
    store.save(ENTRIES);
    expect(store.load()).toEqual(ENTRIES);
  });

  it('stores nothing for an empty outbox', () => {
    const store = createOutboxStorage(memory(), { warn: () => undefined });
    store.save(ENTRIES);
    store.save([]);
    expect(store.load()).toEqual([]);
  });

  it('starts empty and says so when the stored text is not an outbox', () => {
    const warnings: string[] = [];
    const store = createOutboxStorage(memory('{not json'), {
      warn: (message) => warnings.push(message),
    });
    expect(store.load()).toEqual([]);
    expect(warnings).toHaveLength(1);
  });

  it('drops only the unreadable entries and says how many', () => {
    const warnings: string[] = [];
    const stored = JSON.stringify({
      entries: [
        { owner: 'u-1', event: SCREEN_VIEW_EVENT },
        { owner: 'u-1', event: { type: 'made_up', event_id: 'x', client_occurred_at: 't' } },
        { owner: 7, event: SCREEN_VIEW_EVENT },
        { owner: 'u-1', open: 'yes', event: SCREEN_VIEW_EVENT },
        'text',
      ],
    });
    const store = createOutboxStorage(memory(stored), {
      warn: (message) => warnings.push(message),
    });
    expect(store.load()).toEqual([{ owner: 'u-1', open: false, event: SCREEN_VIEW_EVENT }]);
    expect(warnings).toHaveLength(1);
  });
});
