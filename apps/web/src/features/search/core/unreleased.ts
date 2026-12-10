import type { UnreleasedHit, UnreleasedList } from '@features/search/core/hit';

const MIN_GROUPED_VERSIONS = 2;
export const RAIL_CAP = 20;
const PENDING_POLL_MS = 10_000;
const PENDING_POLL_BUDGET_MS = 180_000;
const MAX_PENDING_POLLS = PENDING_POLL_BUDGET_MS / PENDING_POLL_MS;

export function hasManyVersions(hit: UnreleasedHit): boolean {
  return hit.versions.length >= MIN_GROUPED_VERSIONS;
}

export function pendingPollInterval(
  list: UnreleasedList | undefined,
  updates: number,
): number | false {
  return list?.pending === true && updates <= MAX_PENDING_POLLS ? PENDING_POLL_MS : false;
}

export function pollBudgetSpent(list: UnreleasedList | undefined, updates: number): boolean {
  return list?.pending === true && updates > MAX_PENDING_POLLS;
}

export function detailLine(hit: UnreleasedHit): string {
  const parts = [
    hit.artistName,
    hit.releaseDate,
    hit.quality,
    hit.offStreaming ? 'Not on streaming services' : null,
  ];
  return parts.filter((part) => part !== null && part !== '').join(' · ');
}
