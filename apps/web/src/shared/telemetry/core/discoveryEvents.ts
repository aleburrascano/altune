import type { WrongAlbumFields } from '@generated/events.generated';
import {
  buildCompleted,
  buildLibraryAdd,
  buildPlay,
  buildResultClicked,
  buildSearchDegraded,
  buildSearchFailed,
  buildSkip,
  enumOf,
  optionalId,
  RESULT_CLICKED_CONFIDENCE,
  RESULT_CLICKED_KIND,
  WRONG_ALBUM_KIND,
} from '@generated/events.generated';
import { ApiError, correlationIdOf } from '@shared/failure';
import { kindOfError } from '@shared/telemetry/core/clientErrors';
import type { BuiltEvent, Row } from '@shared/telemetry/core/events';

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
  readonly confidence: string | null;
}

export interface LibraryAdd {
  readonly provider: string | null;
  readonly externalId: string | null;
  readonly year: number | null;
  readonly resultSignature: string | null;
}

export interface ProviderOutcome {
  readonly provider: string;
  readonly status: string;
}

export interface ListenedTrack {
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

export function listPosition(
  ranked: readonly RankedResult[],
  tapped: RankedResult,
  rowPosition: number,
): number {
  const rank = resultRank(ranked, tapped);
  return rank >= 0 ? rank : rowPosition;
}

export function resultClickedEvent(
  searchId: string | null,
  tapped: TappedResult,
  rowPosition: number,
  ranked: readonly RankedResult[],
): BuiltEvent {
  return buildResultClicked(
    {
      kind: enumOf(RESULT_CLICKED_KIND, tapped.kind),
      confidence: enumOf(RESULT_CLICKED_CONFIDENCE, tapped.confidence),
      provider: optionalId('provider', tapped.provider),
      external_id: optionalId('external_id', tapped.externalId),
      ...signatureField(tapped.resultSignature),
      position: listPosition(ranked, tapped, rowPosition),
    },
    searchIdOf(searchId),
  );
}

export function libraryAddEvent(searchId: string | null, added: LibraryAdd): BuiltEvent {
  return buildLibraryAdd(
    {
      provider: optionalId('provider', added.provider),
      external_id: optionalId('external_id', added.externalId),
      year: added.year,
      ...signatureField(added.resultSignature),
    },
    searchIdOf(searchId),
  );
}

export function wrongAlbumPayload(report: RankedResult): WrongAlbumFields {
  return {
    kind: enumOf(WRONG_ALBUM_KIND, report.kind),
    provider: optionalId('provider', report.provider),
    external_id: optionalId('external_id', report.externalId),
    ...signatureField(report.resultSignature),
  };
}

export function searchFailedEvent(error: unknown, source: QueryFailureSource): BuiltEvent | null {
  if (kindOfError(error) === 'cancelled') return null;
  const correlationId = correlationIdOf(error);
  return buildSearchFailed({
    source,
    ...(error instanceof ApiError ? { status: error.status } : null),
    ...(correlationId === undefined ? null : { correlation_id: correlationId }),
  });
}

export function searchDegradedEvent(
  searchId: string | null,
  resultCount: number,
  providers: readonly ProviderOutcome[],
): BuiltEvent {
  const degraded: Row[] = providers
    .filter(({ status }) => status !== 'ok')
    .map(({ provider, status }) => ({ provider, status }));
  return buildSearchDegraded(
    { result_count: resultCount, degraded_providers: degraded },
    searchIdOf(searchId),
  );
}

type ListenFields = Parameters<typeof buildPlay>[0];

const LISTEN_BUILDERS: Readonly<
  Record<ListenSignalType, (fields: ListenFields, searchId?: string) => BuiltEvent>
> = {
  play: buildPlay,
  skip: buildSkip,
  completed: buildCompleted,
};

export function listenEvent(
  type: ListenSignalType,
  track: ListenedTrack,
  dwellMs: number | null,
): BuiltEvent {
  return LISTEN_BUILDERS[type](
    {
      source_kind: track.sourceKind,
      track_id: optionalId('track_id', track.trackId),
      surface: optionalId('surface', track.surface),
      ...signatureField(track.resultSignature),
      ...(dwellMs === null ? null : { dwell_ms: Math.round(dwellMs) }),
    },
    searchIdOf(track.searchId),
  );
}
