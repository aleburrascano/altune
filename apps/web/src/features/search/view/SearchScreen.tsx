import { isSearchableQuery } from '@features/search/core/searchQuery';
import { ResultsSection } from '@features/search/view/results/ResultsSection';
import { QueryBox } from '@features/search/view/searchBox/QueryBox';
import { RecentSearches } from '@features/search/view/searchBox/RecentSearches';
import { useDraftQuery } from '@features/search/view/searchBox/useDraftQuery';
import { useQueryHistory } from '@features/search/view/searchBox/useQueryHistory';
import { tooShortHint, useSubmitSearch } from '@features/search/view/searchBox/useSubmitSearch';
import { useSuggestBox } from '@features/search/view/searchBox/useSuggestJourney';
import { strings } from '@generated/strings';

export function SearchScreen() {
  const { text, committed, edit, show } = useDraftQuery();
  const history = useQueryHistory();
  const submitSearch = useSubmitSearch();

  function submit(raw: string): void {
    const query = submitSearch(raw);
    if (query !== null) show(query);
  }

  const suggestBox = useSuggestBox({ text, committed, submit });

  return (
    <section aria-labelledby="search-title" className="sx-wrap">
      <div className="sx-results-head">
        <h1 id="search-title">{strings.search.screen.title}</h1>
        <QueryBox
          value={text}
          hint={tooShortHint(text)}
          suggestions={suggestBox.suggestions}
          onChange={edit}
          onSubmit={() => {
            submit(text);
          }}
          onPick={suggestBox.pick}
          onClear={() => {
            show('');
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
