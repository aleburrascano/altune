import { searchPath } from '@features/search/core/routes';
import { tooShortHint, useSubmitSearch } from '@features/search/view/useSubmitSearch';
import { strings } from '@generated/strings';
import { Icon } from '@shared/icons';
import type { FormEvent } from 'react';
import { useId, useState } from 'react';
import { useNavigate } from 'react-router-dom';

const ICON_PX = 20;

export function FrameSearch() {
  const navigate = useNavigate();
  const submitSearch = useSubmitSearch();
  const [text, setText] = useState('');
  const hintId = useId();
  const inputId = useId();
  const hint = tooShortHint(text);

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    const query = submitSearch(text);
    if (query === null) return;
    void navigate(searchPath(query));
  }

  return (
    <search className="topbar-search">
      <Icon name="search" size={ICON_PX} />
      <form onSubmit={submit} className="contents">
        <label htmlFor={inputId} className="sr-only">
          {strings.search.query.field.label}
        </label>
        <input
          id={inputId}
          type="search"
          autoComplete="off"
          placeholder={strings.search.query.field.label}
          value={text}
          aria-describedby={hint === null ? undefined : hintId}
          onChange={(event) => {
            setText(event.currentTarget.value);
          }}
        />
        {hint !== null && (
          <p id={hintId} role="status" className="sr-only">
            {hint}
          </p>
        )}
      </form>
    </search>
  );
}
