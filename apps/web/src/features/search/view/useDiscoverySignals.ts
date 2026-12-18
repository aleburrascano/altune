import type { Hit, HitSource } from '@features/search/core/hit';
import type { SearchPage } from '@features/search/core/resultPage';
import { usePerformAction } from '@shared/actions';
import type { QueryFailureSource, RankedResult, Telemetry } from '@shared/telemetry';
import {
  beginDetailShown,
  beginResultTapped,
  beginScrolledToEndOfPage,
  buildResultPicked,
  continueDetailShown,
  DETAIL_SHOWN_KIND,
  endDetailLeft,
  endDetailSettled,
  endNextPageShown,
  endSearchEnded,
  enumOf,
  holdCopy,
  holdStarted,
  listPosition,
  RESULT_PICKED_KIND,
  recordEnded,
  recordStarted,
  resultClickedEvent,
  searchDegradedEvent,
  searchFailedEvent,
  useTelemetry,
} from '@shared/telemetry';
import { useEffect, useRef } from 'react';

const NO_RANKED: readonly RankedResult[] = [];

export interface ResultTap {
  readonly searchId: string | null;
  readonly onTap: (hit: Hit, position: number) => void;
}

function rankedOf(hit: Hit) {
  const source = hit.sources[0];
  return {
    kind: hit.kind,
    provider: source?.provider ?? null,
    externalId: source?.externalId ?? null,
    resultSignature: hit.resultSignature,
  };
}

export function useReportQueryFailure(error: unknown, source: QueryFailureSource): void {
  const telemetry = useTelemetry();
  const reported = useRef(new WeakSet());
  useEffect(() => {
    if (!(error instanceof Error) || reported.current.has(error)) return;
    reported.current.add(error);
    const event = searchFailedEvent(error, source);
    if (event !== null) telemetry.record(event);
  }, [error, source, telemetry]);
}

export function useReportDegradedSearch(page: SearchPage | undefined): void {
  const telemetry = useTelemetry();
  const reportedFor = useRef<string | null>(null);
  useEffect(() => {
    if (page === undefined || !page.partial) return;
    const key = page.searchId ?? page.query;
    if (reportedFor.current === key) return;
    reportedFor.current = key;
    telemetry.record(searchDegradedEvent(page.searchId, page.results.length, page.providers));
  }, [page, telemetry]);
}

export function subjectOf(source: HitSource | undefined): string {
  return `${source?.provider ?? ''}:${source?.externalId ?? ''}`;
}

function endSearchWithPick(telemetry: Telemetry, searchId: string | null): void {
  if (searchId === null) return;
  const shown = telemetry.journeys.take('results_shown', searchId);
  if (shown !== undefined)
    recordEnded(telemetry, endSearchEnded(shown, { no_pick: false }, searchId));
}

export function useResultTap(page: SearchPage | undefined): ResultTap {
  const telemetry = useTelemetry();
  const perform = usePerformAction();
  const searchId = page?.searchId ?? null;
  return {
    searchId,
    onTap: (hit, rowPosition) => {
      const tapped = { ...rankedOf(hit), confidence: hit.confidence };
      const ranked = page === undefined ? NO_RANKED : page.results.map(rankedOf);
      const position = listPosition(ranked, tapped, rowPosition);
      telemetry.record(resultClickedEvent(searchId, tapped, rowPosition, ranked));
      const started =
        searchId === null
          ? beginResultTapped(telemetry.journeyEnv)
          : beginResultTapped(telemetry.journeyEnv, searchId);
      perform(
        'track-detail.result.open',
        holdStarted(telemetry, started, subjectOf(hit.sources[0])),
      );
      const top = page?.topResult?.resultSignature ?? null;
      telemetry.record(
        buildResultPicked(
          {
            position,
            kind: enumOf(RESULT_PICKED_KIND, hit.kind),
            was_top_result: top !== null && top === hit.resultSignature,
            via: 'click',
            result_signature: hit.resultSignature,
          },
          searchId ?? undefined,
        ),
      );
      endSearchWithPick(telemetry, searchId);
    },
  };
}

const NEXT_PAGE_SUBJECT = 'search-next-page';

export interface NextPageEvents {
  readonly begin: () => void;
}

export function useNextPageEvents(pageCount: number, searchId: string | null): NextPageEvents {
  const telemetry = useTelemetry();
  const askedAt = useRef<number | null>(null);
  useEffect(() => {
    if (askedAt.current === null || pageCount <= askedAt.current) return;
    askedAt.current = null;
    const asked = telemetry.journeys.take('scrolled_to_end_of_page', NEXT_PAGE_SUBJECT);
    if (asked !== undefined) recordEnded(telemetry, endNextPageShown(asked));
  }, [pageCount, telemetry]);
  return {
    begin: () => {
      askedAt.current = pageCount;
      const started =
        searchId === null
          ? beginScrolledToEndOfPage(telemetry.journeyEnv)
          : beginScrolledToEndOfPage(telemetry.journeyEnv, searchId);
      recordStarted(telemetry, started, NEXT_PAGE_SUBJECT);
    },
  };
}

export function useSearchEnd(searchId: string | null): void {
  const telemetry = useTelemetry();
  useEffect(() => {
    if (searchId === null) return undefined;
    return () => {
      const shown = telemetry.journeys.take('results_shown', searchId);
      if (shown === undefined) return;
      recordEnded(telemetry, endSearchEnded(shown, { no_pick: true }, searchId));
    };
  }, [telemetry, searchId]);
}

export function useDetailSession(kind: Hit['kind'], subject: string): void {
  const telemetry = useTelemetry();
  useEffect(() => {
    const tapped = telemetry.journeys.take('result_tapped', subject);
    const fields = { kind: enumOf(DETAIL_SHOWN_KIND, kind) };
    const continued =
      tapped === undefined ? undefined : continueDetailShown(tapped, telemetry.journeyEnv, fields);
    const started = continued ?? beginDetailShown(telemetry.journeyEnv, fields);
    recordStarted(telemetry, started, subject);
    holdCopy(telemetry, started, settledSubject(subject));
    return () => {
      telemetry.journeys.take('detail_shown', settledSubject(subject));
      const open = telemetry.journeys.take('detail_shown', subject);
      if (open !== undefined) recordEnded(telemetry, endDetailLeft(open));
    };
  }, [telemetry, kind, subject]);
}

function settledSubject(subject: string): string {
  return `${subject}#settled`;
}

export interface SettledContent {
  readonly kind: 'album_tracks' | 'artist_content' | 'related_tracks';
  readonly status: 'pending' | 'error' | 'success';
  readonly count: number;
}

function contentStatusOf({ status, count }: SettledContent): 'ok' | 'empty' | 'failed' {
  if (status === 'error') return 'failed';
  return count === 0 ? 'empty' : 'ok';
}

export function useDetailSettled(subject: string, content: SettledContent): void {
  const telemetry = useTelemetry();
  const { kind, status, count } = content;
  useEffect(() => {
    if (status === 'pending') return;
    const open = telemetry.journeys.take('detail_shown', settledSubject(subject));
    if (open === undefined) return;
    recordEnded(
      telemetry,
      endDetailSettled(open, {
        content_status: contentStatusOf({ kind, status, count }),
        content_kind: kind,
        complete: status === 'success',
        shown_count: count,
      }),
    );
  }, [telemetry, subject, kind, status, count]);
}
