import type { TrackKey } from '@shared/catalog';
import { trackKeyOf } from '@testing/typedDoubles';

import {
  createRecoveryBudget,
  type RecoveryBudget,
} from '@features/playback/adapters/native/recoveryBudget';

const MAX_TRACKED_RECOVERIES = 64;
const RECOVERY_ATTEMPTS_PER_TRACK = 2;
const RECOVERY_COOLDOWN_BASE_MS = 30_000;

const KEY = trackKeyOf('library:trk-1');
const OTHER_KEY = trackKeyOf('library:trk-2');
const START = Date.parse('2026-09-19T10:00:00Z');
const MEMORY_WINDOW_MINUTES = 10;
const MS_PER_MINUTE = 60_000;
const MEMORY_WINDOW_MS = MEMORY_WINDOW_MINUTES * MS_PER_MINUTE;
const EXTRA_CLAIMS_PAST_CAP = 3;
const SECOND_COOLDOWN_MULTIPLIER = 2;

let budget: RecoveryBudget;

beforeEach(() => {
  budget = createRecoveryBudget();
});

function claimRecoveryAttempt(key: TrackKey, now: number): boolean {
  return budget.claim(key, now);
}

function resetRecoveryBudget(): void {
  budget.reset();
}

function spendBudget(key: TrackKey, now: number): void {
  for (let i = 0; i < RECOVERY_ATTEMPTS_PER_TRACK; i += 1) claimRecoveryAttempt(key, now);
}

describe('claimRecoveryAttempt', () => {
  it('grants the per-track attempts back to back, then refuses', () => {
    const grants = Array.from({ length: RECOVERY_ATTEMPTS_PER_TRACK + EXTRA_CLAIMS_PAST_CAP }, () =>
      claimRecoveryAttempt(KEY, START),
    );

    expect(grants.filter(Boolean)).toHaveLength(RECOVERY_ATTEMPTS_PER_TRACK);
  });

  it('keeps refusing until the base cooldown has passed, then grants one more', () => {
    spendBudget(KEY, START);

    expect(claimRecoveryAttempt(KEY, START + RECOVERY_COOLDOWN_BASE_MS - 1)).toBe(false);
    expect(claimRecoveryAttempt(KEY, START + RECOVERY_COOLDOWN_BASE_MS)).toBe(true);
  });

  it('doubles the cooldown for each attempt past the cap', () => {
    spendBudget(KEY, START);
    const third = START + RECOVERY_COOLDOWN_BASE_MS;
    claimRecoveryAttempt(KEY, third);

    expect(claimRecoveryAttempt(KEY, third + RECOVERY_COOLDOWN_BASE_MS)).toBe(false);
    expect(
      claimRecoveryAttempt(KEY, third + SECOND_COOLDOWN_MULTIPLIER * RECOVERY_COOLDOWN_BASE_MS),
    ).toBe(true);
  });

  it('holds a separate budget per track', () => {
    spendBudget(KEY, START);

    expect(claimRecoveryAttempt(OTHER_KEY, START)).toBe(true);
  });

  it('forgets a track once the memory window has passed, restoring its budget', () => {
    spendBudget(KEY, START);

    const grants = Array.from({ length: RECOVERY_ATTEMPTS_PER_TRACK }, () =>
      claimRecoveryAttempt(KEY, START + MEMORY_WINDOW_MS),
    );

    expect(grants.every(Boolean)).toBe(true);
  });

  it('forgets a track when the clock goes backwards, restoring its budget', () => {
    spendBudget(KEY, START);

    const grants = Array.from({ length: RECOVERY_ATTEMPTS_PER_TRACK }, () =>
      claimRecoveryAttempt(KEY, START - 1),
    );

    expect(grants.every(Boolean)).toBe(true);
  });

  it('refuses a new key once it tracks the maximum number of failing tracks', () => {
    for (let i = 0; i < MAX_TRACKED_RECOVERIES; i += 1) {
      claimRecoveryAttempt(trackKeyOf(`library:f${i}`), START);
    }

    expect(claimRecoveryAttempt(OTHER_KEY, START)).toBe(false);
  });

  it('still serves a tracked key when the table is full', () => {
    claimRecoveryAttempt(KEY, START);
    for (let i = 1; i < MAX_TRACKED_RECOVERIES; i += 1) {
      claimRecoveryAttempt(trackKeyOf(`library:f${i}`), START);
    }

    expect(claimRecoveryAttempt(KEY, START)).toBe(true);
  });

  it('starts every track fresh after a reset', () => {
    spendBudget(KEY, START);

    resetRecoveryBudget();

    expect(claimRecoveryAttempt(KEY, START)).toBe(true);
  });
});
