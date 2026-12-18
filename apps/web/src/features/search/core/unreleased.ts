import type { Hit, HitSource, SourceLink } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import type { SaveState } from '@features/search/core/owned';
import { saveStateOf } from '@features/search/core/owned';
import { strings } from '@generated/strings';
import type { AcquisitionStatus } from '@shared/ui';
import { formatDuration } from '@shared/ui';

export interface UnreleasedVersion {
  readonly title: string;
  readonly label: string | null;
  readonly quality: string | null;
  readonly openUrl: string | null;
  readonly openHost: string | null;
  readonly audioLinks: readonly SourceLink[];
  readonly durationSeconds: number | null;
  readonly releaseDate: string | null;
}

export interface UnreleasedHit {
  readonly identityKey: string;
  readonly title: string;
  readonly artistName: string | null;
  readonly coverUrl: string | null;
  readonly releaseDate: string | null;
  readonly quality: string | null;
  readonly versions: readonly UnreleasedVersion[];
  readonly openUrl: string | null;
  readonly openHost: string | null;
  readonly offStreaming: boolean;
  readonly geniusUrl: string | null;
  readonly hasMedia: boolean | null;
  readonly bestVersionTitle: string | null;
  readonly audioLinks: readonly HitSource[];
  readonly ownedTrackId: string | null;
  readonly ownedStatus: AcquisitionStatus | null;
}

export interface UnreleasedList {
  readonly items: readonly UnreleasedHit[];
  readonly pending: boolean;
}

const UNRELEASED_ALBUM = 'UNRELEASED';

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

export type UnreleasedSaveState = Exclude<SaveState, 'ready'>;

export type UnreleasedCardState = UnreleasedSaveState | 'play' | 'open' | 'genius' | 'disabled';

export function isSaveCardState(state: UnreleasedCardState): state is UnreleasedSaveState {
  return state === 'add' || state === 'saving' || state === 'failed' || state === 'unknown';
}

export function unreleasedAsHit(hit: UnreleasedHit, artistName: string | null): Hit {
  return {
    kind: 'track',
    title: hit.bestVersionTitle ?? hit.title,
    subtitle: artistName,
    imageUrl: hit.coverUrl,
    identityKey: hit.identityKey,
    favoriteKey: '',
    sources: hit.audioLinks,
    year: null,
    durationSeconds: null,
    explicit: null,
    album: UNRELEASED_ALBUM,
    isrc: null,
    genre: null,
    mbid: null,
    trackNumber: null,
    previewUrl: null,
    featuredArtists: [],
    links: [],
    details: NO_DETAILS,
    hasLyrics: false,
    inLibrary: false,
    collapsedArtists: 0,
    trackCount: null,
    recordType: 'unknown',
    ownedTrackId: hit.ownedTrackId,
    ownedStatus: hit.ownedStatus,
    ownedCount: null,
    resultSignature: null,
    confidence: 'medium',
  };
}

function fallbackState(hit: UnreleasedHit): UnreleasedCardState {
  if (hit.openUrl !== null) return 'open';
  return hit.geniusUrl === null ? 'disabled' : 'genius';
}

function saveCardState(track: Hit): UnreleasedCardState {
  const state = saveStateOf(track);
  return state === 'ready' ? 'play' : state;
}

export function unreleasedCardState(
  hit: UnreleasedHit,
  artistName: string | null,
): UnreleasedCardState {
  const track = unreleasedAsHit(hit, artistName);
  if (hit.ownedStatus === 'ready' && hit.ownedTrackId !== null) return 'play';
  if (hit.audioLinks.length === 0) return fallbackState(hit);
  return artistName === null || artistName === '' ? 'disabled' : saveCardState(track);
}

export function versionLine(version: UnreleasedVersion): string | null {
  const parts = [
    version.durationSeconds === null ? null : formatDuration(version.durationSeconds),
    version.releaseDate,
  ].filter((part) => part !== null && part !== '');
  return parts.length === 0 ? null : parts.join(' · ');
}

export function detailLine(hit: UnreleasedHit): string {
  const parts = [
    hit.artistName,
    hit.releaseDate,
    hit.quality,
    hit.offStreaming ? strings.search.unreleased.offStreaming.status : null,
  ];
  return parts.filter((part) => part !== null && part !== '').join(' · ');
}
