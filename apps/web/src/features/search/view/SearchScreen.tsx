import { QUERY_PARAM } from '@features/search/core/routes';
import { committableQuery, isSearchableQuery } from '@features/search/core/searchQuery';
import { ResultsSection } from '@features/search/view/results/ResultsSection';
import { QueryBox } from '@features/search/view/searchBox/QueryBox';
import { RecentSearches } from '@features/search/view/searchBox/RecentSearches';
import { useAddressQuery } from '@features/search/view/searchBox/useAddressQuery';
import { useQueryHistory } from '@features/search/view/searchBox/useQueryHistory';
import { TOO_SHORT_HINT, useSubmitSearch } from '@features/search/view/searchBox/useSubmitSearch';
import { useSuggestBox } from '@features/search/view/searchBox/useSuggestJourney';
import { strings } from '@generated/strings';
import { useDebouncedValue } from '@shared/ui';
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';

const SEARCH_DEBOUNCE_MS = 300;

type CommitMode = 'push' | 'replace';

export function SearchScreen() {
  const [, setParams] = useSearchParams();
  const committed = useAddressQuery();
  const [text, setText] = useState(committed);
  const debounced = useDebouncedValue(text, SEARCH_DEBOUNCE_MS);
  const handled = useRef(debounced);
  const history = useQueryHistory();
  const submitSearch = useSubmitSearch();
  const typed = committableQuery(text);

  useEffect(() => {
    setText((current) => (committableQuery(current) === committed ? current : committed));
  }, [committed]);

  function commit(query: string, mode: CommitMode): void {
    setParams(
      query === '' ? new URLSearchParams() : new URLSearchParams({ [QUERY_PARAM]: query }),
      {
        replace: mode === 'replace',
      },
    );
  }

  useEffect(() => {
    if (handled.current === debounced) return;
    if (debounced !== text) return;
    handled.current = debounced;
    const wanted = committableQuery(debounced);
    if (wanted === committed) return;
    if (wanted === '' || isSearchableQuery(wanted)) {
      setParams(
        wanted === '' ? new URLSearchParams() : new URLSearchParams({ [QUERY_PARAM]: wanted }),
        { replace: true },
      );
    }
  }, [debounced, text, committed, setParams]);

  function submit(raw: string): void {
    const query = submitSearch(raw);
    if (query === null) return;
    setText(query);
    commit(query, 'push');
  }

  const suggestBox = useSuggestBox({ text, committed, submit });
  const tooShort = typed !== '' && !isSearchableQuery(typed);

  return (
    <section aria-labelledby="search-title" className="sx-wrap">
      <div className="sx-results-head">
        <h1 id="search-title">{strings.search.screen.title}</h1>
        <QueryBox
          value={text}
          hint={tooShort ? TOO_SHORT_HINT : null}
          suggestions={suggestBox.suggestions}
          onChange={setText}
          onSubmit={() => {
            submit(text);
          }}
          onPick={suggestBox.pick}
          onClear={() => {
            setText('');
            commit('', 'push');
          }}
        />
      </div>
      {isSearchableQuery(committed) ? (
        <ResultsSection key={committed} query={committed} />
      ) : (
        <RecentSearches
          items={history.items}
          loading={history.loading}
          loadFailed={history.loadFailed}
          clearing={history.clearing}
          clearFailure={history.clearFailure}
          onPick={submit}
          onClear={history.clear}
          onReload={history.reload}
        />
      )}
    </section>
  );
}
