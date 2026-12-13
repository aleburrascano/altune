import { backfillSummary, backfillWholeLibrary } from '@features/settings/core/backfill';
import type { BackfillPage, SettingsPort } from '@features/settings/ports/settingsPorts';
import { ContractError } from '@shared/failure';
import { describe, expect, it } from 'vitest';

const FIRST_PAGE: BackfillPage = {
  scanned: 500,
  updated: 4,
  failed: 2,
  truncated: true,
  nextOffset: 500,
};
const LAST_PAGE: BackfillPage = {
  scanned: 30,
  updated: 1,
  failed: 1,
  truncated: false,
  nextOffset: 530,
};
const SCANNED_ALL = 530;
const UPDATED_ALL = 5;
const FAILED_ALL = 3;

interface PagedPort {
  port: SettingsPort;
  offsets: number[];
}

function portOf(pages: readonly BackfillPage[]): PagedPort {
  const offsets: number[] = [];
  const queue = [...pages];
  const port: SettingsPort = {
    backfillFeatured: (offset) => {
      offsets.push(offset);
      const next = queue.shift();
      return next === undefined ? Promise.reject(new Error('no page')) : Promise.resolve(next);
    },
    clearSearchHistory: () => Promise.resolve(),
  };
  return { port, offsets };
}

describe('backfilling the whole library', () => {
  it('follows next_offset page by page and adds the pages up', async () => {
    const { port, offsets } = portOf([FIRST_PAGE, LAST_PAGE]);

    const total = await backfillWholeLibrary(port);

    expect(offsets).toEqual([0, FIRST_PAGE.nextOffset]);
    expect(total).toEqual({ scanned: SCANNED_ALL, updated: UPDATED_ALL, failed: FAILED_ALL });
  });

  it('fails instead of looping when a page does not move the offset on', async () => {
    const { port } = portOf([FIRST_PAGE, { ...FIRST_PAGE, nextOffset: FIRST_PAGE.nextOffset }]);

    await expect(backfillWholeLibrary(port)).rejects.toBeInstanceOf(ContractError);
  });

  it('stops with the server failure when a later page is refused', async () => {
    const { port } = portOf([FIRST_PAGE]);

    await expect(backfillWholeLibrary(port)).rejects.toThrow('no page');
  });

  it('words the total', () => {
    expect(backfillSummary({ scanned: SCANNED_ALL, updated: UPDATED_ALL, failed: 0 })).toBe(
      'Updated 5 of 530 songs.',
    );
  });

  it('says how many songs could not be resolved when any failed', () => {
    expect(
      backfillSummary({ scanned: SCANNED_ALL, updated: UPDATED_ALL, failed: FAILED_ALL }),
    ).toBe('Updated 5 of 530 songs. 3 could not be resolved.');
  });
});
