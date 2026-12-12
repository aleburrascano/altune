import type { LibraryChip, LibrarySort } from '@features/library/core/libraryView';
import { LIBRARY_CHIPS, MAX_QUERY_LENGTH, sortOptionsOf } from '@features/library/core/libraryView';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import type { FormEvent } from 'react';
import { useId } from 'react';

interface LibraryControlsProps {
  chip: LibraryChip;
  sort: LibrarySort;
  text: string;
  hint: string | null;
  onText: (text: string) => void;
  onSubmit: () => void;
  onClear: () => void;
  onChip: (chip: LibraryChip) => void;
  onSort: (sort: LibrarySort) => void;
}

export function LibraryControls({
  chip,
  sort,
  text,
  hint,
  onText,
  onSubmit,
  onClear,
  onChip,
  onSort,
}: LibraryControlsProps) {
  const ids = useId();
  const perform = usePerformAction();

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    perform('library-browse.query.submit');
    onSubmit();
  }

  return (
    <div className="grid gap-3">
      <search>
        <form onSubmit={submit} className="grid gap-1">
          <label htmlFor={`${ids}-q`} className="sr-only">
            {strings.library.search.field.label}
          </label>
          <div className="search-field">
            <input
              id={`${ids}-q`}
              type="search"
              className="field"
              autoComplete="off"
              enterKeyHint="search"
              maxLength={MAX_QUERY_LENGTH}
              placeholder={strings.library.search.placeholder}
              value={text}
              aria-describedby={hint === null ? undefined : `${ids}-hint`}
              onChange={(event) => {
                onText(event.target.value);
              }}
            />
            {text !== '' && (
              <ActionButton action="library-browse.query.clear" className="button" onAct={onClear}>
                {strings.library.search.clear.action}
              </ActionButton>
            )}
          </div>
          {hint !== null && (
            <p id={`${ids}-hint`} className="muted result-line">
              {hint}
            </p>
          )}
        </form>
      </search>
      <ul className="chip-row" aria-label={strings.library.chips.label}>
        {LIBRARY_CHIPS.map((entry) => (
          <li key={entry.chip}>
            <ActionButton
              action="library-browse.filter.select"
              className="chip"
              aria-pressed={entry.chip === chip}
              onAct={() => {
                onChip(entry.chip);
              }}
            >
              {entry.label}
            </ActionButton>
          </li>
        ))}
      </ul>
      <div className="sort-control">
        <label htmlFor={`${ids}-sort`}>{strings.library.sort.field.title}</label>
        <select
          id={`${ids}-sort`}
          className="field"
          value={sort}
          onChange={(event) => {
            const picked = sortOptionsOf(chip).find((option) => option.sort === event.target.value);
            if (picked !== undefined) onSort(picked.sort);
          }}
        >
          {sortOptionsOf(chip).map((option) => (
            <option key={option.sort} value={option.sort}>
              {option.label}
            </option>
          ))}
        </select>
      </div>
    </div>
  );
}
