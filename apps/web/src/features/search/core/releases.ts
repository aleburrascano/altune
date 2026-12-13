import type { Hit, RecordType } from '@features/search/core/hit';

export type ReleaseGroup = 'albums' | 'singles' | 'compilations';

export interface ReleaseSection {
  readonly group: ReleaseGroup;
  readonly items: readonly Hit[];
}

const GROUPS: readonly ReleaseGroup[] = ['albums', 'singles', 'compilations'];

function releaseGroupOf(recordType: RecordType): ReleaseGroup {
  switch (recordType) {
    case 'album':
    case 'unknown':
      return 'albums';
    case 'single':
    case 'ep':
      return 'singles';
    case 'compilation':
      return 'compilations';
  }
}

export function releaseSections(releases: readonly Hit[]): readonly ReleaseSection[] {
  return GROUPS.map((group) => ({
    group,
    items: releases.filter((hit) => releaseGroupOf(hit.recordType) === group),
  })).filter((section) => section.items.length > 0);
}
