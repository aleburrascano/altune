import {
  buildCompleted,
  buildLibraryAdd,
  buildPlay,
  buildResultClicked,
  buildSearchDegraded,
  buildSearchFailed,
  buildSkip,
} from '@generated/events.generated';
import { ApiError, correlationIdOf } from '@shared/failure';
import { kindOfError } from '@shared/telemetry/core/clientErrors';
import type { ClientEvent, EventPayload, Row } from '@shared/telemetry/core/events';

export type QueryFailureSource =
  | 'search'
  | 'unreleased_search'
  | 'suggest'
  | 'history'
  | 'record_history'
  | 'clear_history';

export type ListenSignalType = 'play' | 'skip' | 'completed';

export interface RankedResult {
  readonly kind: string;
  readonly provider: string | null;
  readonly externalId: string | null;
  readonly resultSignature: string | null;
}

export interface TappedResult extends RankedResult {
  readonly title: string;
  readonly subtitle: string | null;
  readonly confidence: string | null;
}

export interface LibraryAdd {
  readonly title: string;
  readonly artist: string;
  readonly album: string | null;
  readonly year: number | null;
  readonly resultSignature: string | null;
}

export interface WrongAlbum {
  readonly kind: string;
  readonly title: string;
  readonly subtitle: string | null;
  readonly album: string | null;
  readonly resultSignature: string | null;
}

export interface ProviderOutcome {
  readonly provider: string;
  readonly status: string;
}

export interface ListenedTrack {
  readonly title: string;
  readonly artist: string;
  readonly sourceKind: 'library' | 'preview';
  readonly trackId: string | null;
  readonly surface: string | null;
  readonly resultSignature: string | null;
  readonly searchId: string | null;
}

function isPresent(text: string | null): text is string {
  return text !== null && text !== '';
}

function searchIdOf(searchId: string | null): string | undefined {
  return isPresent(searchId) ? searchId : undefined;
}

function signatureField(signature: string | null): Row | null {
  return isPresent(signature) ? { result_signature: signature } : null;
}

function hasSource(candidate: RankedResult): boolean {
  return candidate.provider !== null && isPresent(candidate.externalId);
}

function sameSource(a: RankedResult, b: RankedResult): boolean {
  return (
    a.kind === b.kind &&
    hasSource(a) &&
    hasSource(b) &&
    a.provider === b.provider &&
    a.externalId === b.externalId
  );
}

function sameSignature(a: RankedResult, b: RankedResult): boolean {
  return isPresent(a.resultSignature) && a.resultSignature === b.resultSignature;
}

function resultRank(ranked: readonly RankedResult[], tapped: RankedResult): number {
  const bySource = ranked.findIndex((candidate) => sameSource(candidate, tapped));
  return bySource >= 0 ? bySource : ranked.findIndex((row) => sameSignature(tapped, row));
}

export function resultClickedEvent(
  searchId: string | null,
  tapped: TappedResult,
  rowPosition: number,
  ranked: readonly RankedResult[],
): ClientEvent {
  const rank = resultRank(ranked, tapped);
  return buildResultClicked(
    {
      kind: tapped.kind,
      title: tapped.title,
      subtitle: tapped.subtitle,
      confidence: tapped.confidence,
      provider: tapped.provider,
      ...signatureField(tapped.resultSignature),
      position: rank >= 0 ? rank : rowPosition,
    },
    searchIdOf(searchId),
  );
}

export function libraryAddEvent(searchId: string | null, added: LibraryAdd): ClientEvent {
  return buildLibraryAdd(
    {
      title: added.title,
      artist: added.artist,
      album: added.album,
      year: added.year,
      ...signatureField(added.resultSignature),
    },
    searchIdOf(searchId),
  );
}

export function wrongAlbumPayload(report: WrongAlbum): EventPayload {
  return {
    kind: report.kind,
    title: report.title,
    subtitle: report.subtitle,
    album: report.album,
    ...signatureField(report.resultSignature),
  };
}

export function searchFailedEvent(error: unknown, source: QueryFailureSource): ClientEvent | null {
  if (kindOfError(error) === 'cancelled') return null;
  const correlationId = correlationIdOf(error);
  return buildSearchFailed({
    source,
    ...(error instanceof ApiError ? { status: error.status } : null),
    ...(correlationId === undefined ? null : { correlationId }),
  });
}

export function searchDegradedEvent(
  searchId: string | null,
  resultCount: number,
  providers: readonly ProviderOutcome[],
): ClientEvent {
  const degraded: Row[] = providers
    .filter(({ status }) => status !== 'ok')
    .map(({ provider, status }) => ({ provider, status }));
  return buildSearchDegraded(
    { result_count: resultCount, degraded_providers: degraded },
    searchIdOf(searchId),
  );
}

const LISTEN_BUILDERS: Readonly<
  Record<ListenSignalType, (payload?: EventPayload, searchId?: string) => ClientEvent>
> = {
  play: buildPlay,
  skip: buildSkip,
  completed: buildCompleted,
};

export function listenEvent(
  type: ListenSignalType,
  track: ListenedTrack,
  dwellMs: number | null,
): ClientEvent {
  return LISTEN_BUILDERS[type](
    {
      title: track.title,
      artist: track.artist,
      source_kind: track.sourceKind,
      track_id: track.trackId,
      surface: track.surface,
      ...signatureField(track.resultSignature),
      ...(dwellMs === null ? null : { dwell_ms: Math.round(dwellMs) }),
    },
    searchIdOf(track.searchId),
  );
}
