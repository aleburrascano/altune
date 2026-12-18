import { QUERY_PARAM } from '@features/search/core/routes';
import { committableQuery, isSearchableQuery } from '@features/search/core/searchQuery';
import { useAddressQuery } from '@features/search/view/searchBox/useAddressQuery';
import { useDebouncedValue } from '@shared/ui';
import { useEffect, useRef, useState } from 'react';
import { type SetURLSearchParams, useSearchParams } from 'react-router-dom';

const SEARCH_DEBOUNCE_MS = 300;

export interface DraftQuery {
  readonly text: string;
  readonly committed: string;
  readonly edit: (text: string) => void;
  readonly show: (query: string) => void;
}

function writeAddress(setParams: SetURLSearchParams, query: string, replace: boolean): void {
  setParams(query === '' ? new URLSearchParams() : new URLSearchParams({ [QUERY_PARAM]: query }), {
    replace,
  });
}

export function useDraftQuery(): DraftQuery {
  const [, setParams] = useSearchParams();
  const committed = useAddressQuery();
  const [text, setText] = useState(committed);
  const debounced = useDebouncedValue(text, SEARCH_DEBOUNCE_MS);
  const handled = useRef(debounced);

  useEffect(() => {
    setText((current) => (committableQuery(current) === committed ? current : committed));
  }, [committed]);

  useEffect(() => {
    if (handled.current === debounced || debounced !== text) return;
    handled.current = debounced;
    const wanted = committableQuery(debounced);
    if (wanted === committed) return;
    if (wanted === '' || isSearchableQuery(wanted)) writeAddress(setParams, wanted, true);
  }, [debounced, text, committed, setParams]);

  return {
    text,
    committed,
    edit: setText,
    show: (query) => {
      setText(query);
      writeAddress(setParams, query, false);
    },
  };
}
