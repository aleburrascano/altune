import { SEARCH_PATH, searchPath } from '@features/search';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { FormEvent } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { AccountMenu } from '@/web/view/AccountMenu';

interface TopBarProps {
  email: string | undefined;
}

const HOME_PATH = '/';
const QUERY_FIELD = 'q';

function hasOwnSearchBox(pathname: string): boolean {
  return pathname === HOME_PATH || pathname === SEARCH_PATH;
}

export function TopBar({ email }: TopBarProps) {
  const navigate = useNavigate();
  const perform = usePerformAction();
  const { pathname } = useLocation();

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    const typed = new FormData(event.currentTarget).get(QUERY_FIELD);
    const query = typeof typed === 'string' ? typed.trim() : '';
    if (query === '') return;
    perform('discover.query.submit');
    void navigate(searchPath(query));
  }

  return (
    <header className="topbar">
      {!hasOwnSearchBox(pathname) && (
        <search className="topbar-search">
          <Icon name="search" size={20} />
          <form onSubmit={submit} className="contents">
            <label htmlFor="topbar-query" className="sr-only">
              {strings.search.query.field.label}
            </label>
            <input
              id="topbar-query"
              type="search"
              name={QUERY_FIELD}
              autoComplete="off"
              placeholder={strings.search.query.field.label}
            />
          </form>
        </search>
      )}
      <AccountMenu key={pathname} email={email} />
    </header>
  );
}
