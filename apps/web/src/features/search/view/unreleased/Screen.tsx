import type { Hit, HitSource } from '@features/search/core/hit';
import { artistUnreleasedOptions } from '@features/search/core/queries';
import { detailPath } from '@features/search/core/routes';
import { committableQuery, MAX_QUERY_LENGTH } from '@features/search/core/searchQuery';
import type { UnreleasedList as UnreleasedData } from '@features/search/core/unreleased';
import { pollBudgetSpent } from '@features/search/core/unreleased';
import { DetailGate } from '@features/search/view/detail/Gate';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Icon } from '@shared/icons';
import { failureReason, Loading, RetryNotice, useDebouncedValue } from '@shared/ui';
import type { QueryKey } from '@tanstack/react-query';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useId, useState, useSyncExternalStore } from 'react';
import { Link } from 'react-router-dom';

const SEARCH_DEBOUNCE_MS = 250;
const BACK_ICON_PX = 18;

function usePollUpdates(queryKey: QueryKey): number {
  const cache = useQueryClient().getQueryCache();
  const subscribe = useCallback((onChange: () => void) => cache.subscribe(onChange), [cache]);
  return useSyncExternalStore(
    subscribe,
    () => cache.find({ queryKey, exact: true })?.state.dataUpdateCount ?? 0,
  );
}

interface BodyProps {
  hit: Hit;
  source: HitSource;
}

function UnreleasedBody({ hit, source }: BodyProps) {
  const { detail } = useSearchPorts();
  const fieldId = useId();
  const [typed, setTyped] = useState('');
  const q = useDebouncedValue(committableQuery(typed), SEARCH_DEBOUNCE_MS);
  const client = useQueryClient();
  const options = artistUnreleasedOptions(detail, source, hit.title, q);
  const list = useQuery({ ...options, placeholderData: keepPreviousData });
  const updates = usePollUpdates(options.queryKey);
  const artistPath = detailPath(hit);
  return (
    <section aria-labelledby="unreleased-title" className="sx-wrap">
      {artistPath !== null && (
        <Link to={artistPath} className="back">
          <Icon name="chevronDown" size={BACK_ICON_PX} />
          {strings.search.unreleased.back.action({ name: hit.title })}
        </Link>
      )}
      <header className="page-head">
        <div>
          <h1 id="unreleased-title">{strings.search.unreleased.screen.title}</h1>
          <p className="meta">{hit.title}</p>
        </div>
      </header>
      <div className="form-field sx-unrel-field">
        <label htmlFor={fieldId}>{strings.search.unreleased.search.title}</label>
        <input
          id={fieldId}
          type="search"
          className="field"
          maxLength={MAX_QUERY_LENGTH}
          value={typed}
          onChange={(event) => {
            setTyped(event.target.value);
          }}
        />
      </div>
      {list.isError && (
        <RetryNotice
          text={strings.search.unreleased.list.failed({
            reason: failureReason(failureKindOf(list.error)),
          })}
          action="artist-unreleased.list.retry"
          error={list.error}
          onRetry={() => {
            void list.refetch();
          }}
        />
      )}
      {list.data === undefined && !list.isError && (
        <Loading label={strings.search.unreleased.list.loading.status} />
      )}
      {list.isPlaceholderData && (
        <p role="status" className="muted">
          {strings.search.unreleased.list.searching.status}
        </p>
      )}
      {list.data !== undefined && (
        <FoundList
          found={list.data}
          q={q}
          searching={list.isPlaceholderData}
          artistName={hit.title}
          spent={pollBudgetSpent(list.data, updates)}
          onCheckAgain={() => {
            void client.resetQueries({ queryKey: options.queryKey, exact: true });
          }}
        />
      )}
    </section>
  );
}

interface FoundListProps {
  found: UnreleasedData;
  q: string;
  searching: boolean;
  artistName: string;
  spent: boolean;
  onCheckAgain: () => void;
}

function FoundList({ found, q, searching, artistName, spent, onCheckAgain }: FoundListProps) {
  const { items, pending } = found;
  return (
    <>
      <p className="muted num" aria-live="polite">
        {strings.search.unreleased.count({ count: items.length })}
      </p>
      {items.length === 0 && !pending && !searching && (
        <div className="empty">
          <p>
            {q === ''
              ? strings.search.unreleased.list.empty
              : strings.search.unreleased.list.noMatch.empty({ query: q })}
          </p>
        </div>
      )}
      <UnreleasedList hits={items} artistName={artistName} titleLevel="h2" />
      {pending && !spent && (
        <p role="status" className="muted">
          {strings.search.unreleased.list.finding.status}
        </p>
      )}
      {spent && (
        <div className="notice">
          <p role="status">{strings.search.unreleased.list.slow.status}</p>
          <ActionButton
            action="artist-unreleased.check-again"
            className="btn btn-sm"
            onAct={onCheckAgain}
          >
            {strings.search.checkAgain.action}
          </ActionButton>
        </div>
      )}
    </>
  );
}

export function UnreleasedScreen() {
  const detail = useDetailHit('artist');
  return (
    <DetailGate detail={detail} retryAction="artist-unreleased.load.retry">
      {(hit, source) => <UnreleasedBody hit={hit} source={source} />}
    </DetailGate>
  );
}
