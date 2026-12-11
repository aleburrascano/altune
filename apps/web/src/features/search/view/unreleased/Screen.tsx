import type { Hit, HitSource, UnreleasedList as UnreleasedData } from '@features/search/core/hit';
import { artistUnreleasedOptions } from '@features/search/core/queries';
import { detailPath } from '@features/search/core/routes';
import { MAX_QUERY_LENGTH } from '@features/search/core/searchQuery';
import { pollBudgetSpent } from '@features/search/core/unreleased';
import { DetailGate } from '@features/search/view/detail/Gate';
import { useDetailHit } from '@features/search/view/detail/useDetailHit';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';
import { failureKindOf } from '@shared/failure';
import { countLabel, failureText, Loading, RetryNotice, useDebouncedValue } from '@shared/ui';
import type { QueryKey } from '@tanstack/react-query';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useId, useState, useSyncExternalStore } from 'react';
import { Link } from 'react-router-dom';

const SEARCH_DEBOUNCE_MS = 250;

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
  const searchId = useId();
  const [typed, setTyped] = useState('');
  const q = useDebouncedValue(typed.trim(), SEARCH_DEBOUNCE_MS);
  const client = useQueryClient();
  const options = artistUnreleasedOptions(detail, source, hit.title, q);
  const list = useQuery({ ...options, placeholderData: keepPreviousData });
  const updates = usePollUpdates(options.queryKey);
  const artistPath = detailPath(hit);
  return (
    <section aria-labelledby="unreleased-title" className="grid gap-4">
      {artistPath !== null && (
        <Link to={artistPath} className="back-link">
          {`Back to ${hit.title}`}
        </Link>
      )}
      <header className="grid gap-1">
        <h1 id="unreleased-title">Not on streaming</h1>
        <p className="muted">{hit.title}</p>
      </header>
      <div className="grid gap-1">
        <label htmlFor={searchId}>Search these tracks</label>
        <input
          id={searchId}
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
          text={failureText('load unreleased tracks', failureKindOf(list.error))}
          onRetry={() => {
            void list.refetch();
          }}
        />
      )}
      {list.data === undefined && !list.isError && <Loading label="Loading unreleased tracks…" />}
      {list.data !== undefined && (
        <Loaded
          found={list.data}
          q={q}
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

interface LoadedProps {
  found: UnreleasedData;
  q: string;
  artistName: string;
  spent: boolean;
  onCheckAgain: () => void;
}

function Loaded({ found, q, artistName, spent, onCheckAgain }: LoadedProps) {
  const { items, pending } = found;
  return (
    <>
      <p className="muted" aria-live="polite">
        {countLabel(items.length, 'track')}
      </p>
      {items.length === 0 && !pending && (
        <p className="muted">
          {q === '' ? 'No playable tracks for this artist.' : `No matches for “${q}”.`}
        </p>
      )}
      <UnreleasedList hits={items} artistName={artistName} />
      {pending && !spent && (
        <p role="status" className="muted">
          Still finding more…
        </p>
      )}
      {spent && (
        <div className="notice">
          <p role="status" className="muted">
            This is taking longer than usual.
          </p>
          <button type="button" className="button" onClick={onCheckAgain}>
            Check again
          </button>
        </div>
      )}
    </>
  );
}

export function UnreleasedScreen() {
  const detail = useDetailHit('artist');
  return (
    <DetailGate detail={detail}>
      {(hit, source) => <UnreleasedBody hit={hit} source={source} />}
    </DetailGate>
  );
}
