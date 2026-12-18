import type { Suggestion } from '@features/search/core/hit';
import { suggestionsOptions } from '@features/search/core/queries';
import { QUERY_PARAM } from '@features/search/core/routes';
import { committableQuery, isSearchableQuery } from '@features/search/core/searchQuery';
import { SearchBox } from '@features/search/view/QueryBox';
import { RecentSearches } from '@features/search/view/RecentSearches';
import { ResultsSection } from '@features/search/view/ResultsSection';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useAddressQuery } from '@features/search/view/useAddressQuery';
import { useReportQueryFailure } from '@features/search/view/useDiscoverySignals';
import { useSearchHistory } from '@features/search/view/useQueryHistory';
import { TOO_SHORT_HINT, useSubmitSearch } from '@features/search/view/useSubmitSearch';
import { useSuggestJourney } from '@features/search/view/useSuggestJourney';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { useDebouncedValue } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';

const SEARCH_DEBOUNCE_MS = 300;
const SUGGEST_DEBOUNCE_MS = 120;
const NO_SUGGESTIONS: readonly Suggestion[] = [];

type CommitMode = 'push' | 'replace';

export function SearchScreen() {
  const { search } = useSearchPorts();
  const [, setParams] = useSearchParams();
  const committed = useAddressQuery();
  const [text, setText] = useState(committed);
  const debounced = useDebouncedValue(text, SEARCH_DEBOUNCE_MS);
  const handled = useRef(debounced);
  const history = useSearchHistory();
  const suggestionText = useDebouncedValue(text, SUGGEST_DEBOUNCE_MS);
  const suggestions = useQuery(suggestionsOptions(search, committableQuery(suggestionText)));
  useReportQueryFailure(suggestions.error, 'suggest');
  const perform = usePerformAction();
  const submitSearch = useSubmitSearch();
  const typed = committableQuery(text);
  const showSuggestions = isSearchableQuery(typed) && typed !== committed;
  const suggestQuery = committableQuery(suggestionText);
  const suggestionJourney = useSuggestJourney({
    query: showSuggestions && isSearchableQuery(suggestQuery) ? suggestQuery : '',
    shown: suggestions.isSuccess,
  });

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

  function pickSuggestion(picked: string): void {
    const position = suggestions.data?.findIndex((suggestion) => suggestion.text === picked) ?? -1;
    const event = suggestionJourney.picked(Math.max(position, 0));
    if (event !== undefined) perform('discover.suggestion.pick', event);
    submit(picked);
  }

  const tooShort = typed !== '' && !isSearchableQuery(typed);

  return (
    <section aria-labelledby="search-title" className="sx-wrap">
      <div className="sx-results-head">
        <h1 id="search-title">{strings.search.screen.title}</h1>
        <SearchBox
          value={text}
          hint={tooShort ? TOO_SHORT_HINT : null}
          suggestions={showSuggestions ? (suggestions.data ?? NO_SUGGESTIONS) : NO_SUGGESTIONS}
          onChange={setText}
          onSubmit={() => {
            submit(text);
          }}
          onPick={pickSuggestion}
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
