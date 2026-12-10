import { useId } from 'react';
import type { FormEvent } from 'react';
import { LIBRARY_CHIPS, MAX_QUERY_LENGTH, sortOptionsOf } from '@features/library/core/libraryView';
import type { LibraryChip, LibrarySort } from '@features/library/core/libraryView';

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

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    onSubmit();
  }

  return (
    <div className="grid gap-3">
      <form role="search" onSubmit={submit} className="grid gap-1">
        <label htmlFor={`${ids}-q`} className="sr-only">
          Search your library
        </label>
        <div className="search-field">
          <input
            id={`${ids}-q`}
            type="search"
            className="field"
            autoComplete="off"
            enterKeyHint="search"
            maxLength={MAX_QUERY_LENGTH}
            placeholder="Search your library"
            value={text}
            aria-describedby={hint === null ? undefined : `${ids}-hint`}
            onChange={(event) => {
              onText(event.target.value);
            }}
          />
          {text !== '' && (
            <button type="button" className="button" onClick={onClear}>
              Clear
            </button>
          )}
        </div>
        {hint !== null && (
          <p id={`${ids}-hint`} className="muted result-line">
            {hint}
          </p>
        )}
      </form>
      <ul className="chip-row" aria-label="Library sections">
        {LIBRARY_CHIPS.map((entry) => (
          <li key={entry.chip}>
            <button
              type="button"
              className="chip"
              aria-pressed={entry.chip === chip}
              onClick={() => {
                onChip(entry.chip);
              }}
            >
              {entry.label}
            </button>
          </li>
        ))}
      </ul>
      <div className="sort-control">
        <label htmlFor={`${ids}-sort`}>Sort by</label>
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
