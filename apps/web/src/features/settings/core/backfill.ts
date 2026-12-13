import type { BackfillPage, SettingsPort } from '@features/settings/ports/settingsPorts';
import { strings } from '@generated/strings';
import { ContractError } from '@shared/failure';

export interface BackfillTotal {
  readonly scanned: number;
  readonly updated: number;
  readonly failed: number;
}

const NOTHING_YET: BackfillTotal = { scanned: 0, updated: 0, failed: 0 };

function nextOffsetOf(page: BackfillPage, offset: number): number {
  if (page.nextOffset > offset) return page.nextOffset;
  throw new ContractError('featured-backfill.next_offset', 'did not move past the last page');
}

async function pagesFrom(
  port: SettingsPort,
  offset: number,
  sofar: BackfillTotal,
): Promise<BackfillTotal> {
  const page = await port.backfillFeatured(offset);
  const total = {
    scanned: sofar.scanned + page.scanned,
    updated: sofar.updated + page.updated,
    failed: sofar.failed + page.failed,
  };
  if (!page.truncated) return total;
  return pagesFrom(port, nextOffsetOf(page, offset), total);
}

export function backfillWholeLibrary(port: SettingsPort): Promise<BackfillTotal> {
  return pagesFrom(port, 0, NOTHING_YET);
}

export function backfillSummary(total: BackfillTotal): string {
  return total.failed > 0
    ? strings.library.featuredArtists.partial.status(total)
    : strings.library.featuredArtists.updated.status(total);
}
