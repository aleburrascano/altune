import {
  isRecoveryOpen,
  recoveryEntryAt,
  recoveryRemainingMs,
} from '@features/account/core/recoveryWindow';
import { flagOf, numberOf } from '@shared/apiClient';
import { loadCases, namedRows } from '@testing/testCases';
import { describe, expect, it } from 'vitest';

const CASES = loadCases('account', 'recovery-window.json');

describe('the recovery window: the cases shared with the Swift app', () => {
  it.each(namedRows(CASES, 'remaining'))('%s', (_name, row) => {
    const entry = recoveryEntryAt(numberOf(row.openedAtMs, 'openedAtMs'));
    const now = numberOf(row.nowMs, 'nowMs');

    expect(recoveryRemainingMs(entry, now)).toBe(numberOf(row.expectMs, 'expectMs'));
    expect(isRecoveryOpen(entry, now)).toBe(flagOf(row.expectOpen, 'expectOpen'));
  });
});

describe('what counts as a reset-link entry', () => {
  it.each([[], null, undefined, {}, { recovery: true }, { recovery: false, openedAt: 1 }, 'x'])(
    'is closed for %j, which the link page did not write',
    (state) => {
      expect(isRecoveryOpen(state, 1)).toBe(false);
    },
  );
});
