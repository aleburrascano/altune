import type { Suggestion } from '@features/search/core/hit';
import { suggestionsOptions } from '@features/search/core/queries';
import { searchPath } from '@features/search/core/routes';
import {
  committableQuery,
  isSearchableQuery,
  MIN_QUERY_LENGTH,
} from '@features/search/core/searchQuery';
import { SearchBox } from '@features/search/view/QueryBox';
import { RecentSearches } from '@features/search/view/RecentSearches';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useSearchHistory } from '@features/search/view/useQueryHistory';
import { strings } from '@generated/strings';
import { useDebouncedValue } from '@shared/ui';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

const SUGGEST_DEBOUNCE_MS = 120;
const NO_SUGGESTIONS: readonly Suggestion[] = [];
const TOO_SHORT_HINT = strings.library.search.short.body({ count: MIN_QUERY_LENGTH });

export function DiscoverLanding() {
  const { search } = useSearchPorts();
  const navigate = useNavigate();
  const history = useSearchHistory();
  const [text, setText] = useState('');
  const settled = useDebouncedValue(text, SUGGEST_DEBOUNCE_MS);
  const suggestions = useQuery(suggestionsOptions(search, committableQuery(settled)));
  const typed = committableQuery(text);
  const searchable = isSearchableQuery(typed);

  function submit(raw: string): void {
    const query = committableQuery(raw);
    if (!isSearchableQuery(query)) return;
    history.record(query);
    void navigate(searchPath(query));
  }

  return (
    <div className="sx-wrap">
      <section aria-labelledby="discover-title" className="sx-hero">
        <h1 id="discover-title">{strings.search.screen.title}</h1>
        <SearchBox
          value={text}
          hint={typed !== '' && !searchable ? TOO_SHORT_HINT : null}
          suggestions={searchable ? (suggestions.data ?? NO_SUGGESTIONS) : NO_SUGGESTIONS}
          onChange={setText}
          onSubmit={() => {
            submit(text);
          }}
          onPick={submit}
          onClear={() => {
            setText('');
          }}
        />
      </section>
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
    </div>
  );
}
