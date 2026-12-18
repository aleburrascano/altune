import { QueryBox } from '@features/search/view/searchBox/QueryBox';
import { RecentSearches } from '@features/search/view/searchBox/RecentSearches';
import { useQueryHistory } from '@features/search/view/searchBox/useQueryHistory';
import { tooShortHint, useSubmitSearch } from '@features/search/view/searchBox/useSubmitSearch';
import { useSuggestBox } from '@features/search/view/searchBox/useSuggestJourney';
import { strings } from '@generated/strings';
import { Icon } from '@shared/icons';
import { searchPath } from '@shared/routes';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

const ICON_PX = 18;

export function DiscoverLanding() {
  const navigate = useNavigate();
  const history = useQueryHistory();
  const submitSearch = useSubmitSearch();
  const [text, setText] = useState('');

  function submit(raw: string): void {
    const query = submitSearch(raw);
    if (query === null) return;
    void navigate(searchPath(query));
  }

  const suggestBox = useSuggestBox({ text, committed: '', submit });

  return (
    <div className="sx-wrap">
      <section aria-labelledby="discover-title" className="sx-hero">
        <h1 id="discover-title">{strings.search.screen.title}</h1>
        <p className="sx-lede">{strings.search.start.lede.body}</p>
        <QueryBox
          value={text}
          hint={tooShortHint(text)}
          suggestions={suggestBox.suggestions}
          onChange={setText}
          onSubmit={() => {
            submit(text);
          }}
          onPick={suggestBox.pick}
          onClear={() => {
            setText('');
          }}
        />
        <ol className="sx-steps" aria-label={strings.search.start.steps.label}>
          <li>
            <Icon name="search" size={ICON_PX} />
            {strings.search.start.steps.find.title}
          </li>
          <li>
            <Icon name="download" size={ICON_PX} />
            {strings.search.start.steps.save.title}
          </li>
          <li>
            <Icon name="play" size={ICON_PX} />
            {strings.search.start.steps.stream.title}
          </li>
        </ol>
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
