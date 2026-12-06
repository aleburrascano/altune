import { useState } from 'react';
import type { DiscoveryResult } from '@shared/catalog';
import { albumExtras } from '@features/search/core/trackExtras';

const SECTION_CAP = 10;

const RECORD_TYPES: readonly { type: string; label: string }[] = [
  { type: 'album', label: 'Albums' },
  { type: 'single', label: 'Singles' },
  { type: 'ep', label: 'EPs' },
];

type SectionView = 'capped' | 'full';

export interface RecordTypeGroup {
  type: string;
  label: string;
  count: number;
}

export interface DiscographyFilter {
  present: readonly RecordTypeGroup[];
  active: RecordTypeGroup;
  items: readonly DiscoveryResult[];
  capped: readonly DiscoveryResult[];
  hasMore: boolean;
  select: (type: string) => void;
  expand: () => void;
}

function bucketFor(album: DiscoveryResult): string {
  const type = albumExtras(album.extras).recordType?.toLowerCase() ?? 'album';
  return type === 'compilation' ? 'album' : type;
}

function groupByRecordType(albums: readonly DiscoveryResult[]): Map<string, DiscoveryResult[]> {
  const grouped = new Map<string, DiscoveryResult[]>();
  for (const album of albums) {
    const bucket = bucketFor(album);
    const list = grouped.get(bucket);
    if (list) list.push(album);
    else grouped.set(bucket, [album]);
  }
  return grouped;
}

function presentGroups(grouped: Map<string, DiscoveryResult[]>): RecordTypeGroup[] {
  const present: RecordTypeGroup[] = [];
  for (const t of RECORD_TYPES) {
    const count = grouped.get(t.type)?.length ?? 0;
    if (count > 0) present.push({ ...t, count });
  }
  return present;
}

function activeGroupOf(
  present: readonly RecordTypeGroup[],
  firstGroup: RecordTypeGroup,
  selected: string | null,
): RecordTypeGroup {
  return present.find((t) => t.type === selected) ?? firstGroup;
}

const NO_ALBUMS: readonly DiscoveryResult[] = [];

interface SectionWindow {
  items: readonly DiscoveryResult[];
  capped: readonly DiscoveryResult[];
  hasMore: boolean;
}

function windowOf(
  grouped: Map<string, DiscoveryResult[]>,
  active: RecordTypeGroup,
  view: SectionView,
): SectionWindow {
  const items = grouped.get(active.type) ?? NO_ALBUMS;
  const capped = view === 'full' ? items : items.slice(0, SECTION_CAP);
  const hasMore = view === 'capped' && items.length > SECTION_CAP;
  return { items, capped, hasMore };
}

type DerivedFilter = Omit<DiscographyFilter, 'select' | 'expand'>;

function activeAndWindow(
  grouped: Map<string, DiscoveryResult[]>,
  present: readonly RecordTypeGroup[],
  firstGroup: RecordTypeGroup,
  selected: string | null,
  view: SectionView,
) {
  const active = activeGroupOf(present, firstGroup, selected);
  return { active, ...windowOf(grouped, active, view) };
}

function deriveFilter(
  albums: readonly DiscoveryResult[],
  selected: string | null,
  view: SectionView,
): DerivedFilter | null {
  const grouped = groupByRecordType(albums);
  const present = presentGroups(grouped);
  const [firstGroup] = present;
  if (firstGroup === undefined) return null;
  return { present, ...activeAndWindow(grouped, present, firstGroup, selected, view) };
}

function selectHandler(
  setSelected: (type: string) => void,
  setView: (view: SectionView) => void,
): (type: string) => void {
  return (type) => {
    setSelected(type);
    setView('capped');
  };
}

export function useDiscographyFilter(albums: readonly DiscoveryResult[]): DiscographyFilter | null {
  const [view, setView] = useState<SectionView>('capped');
  const [selected, setSelected] = useState<string | null>(null);
  const derived = deriveFilter(albums, selected, view);
  if (derived === null) return null;
  return {
    ...derived,
    select: selectHandler(setSelected, setView),
    expand: () => setView('full'),
  };
}

export { SECTION_CAP };
