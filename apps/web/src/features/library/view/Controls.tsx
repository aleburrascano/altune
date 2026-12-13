import type { LibraryChip, LibrarySort } from '@features/library/core/libraryView';
import { LIBRARY_CHIPS, MAX_QUERY_LENGTH, sortOptionsOf } from '@features/library/core/libraryView';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { FormEvent } from 'react';
import { useId } from 'react';

const GLYPH_PX = 18;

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
    <div className="stack">
      <div className="controls">
        <ul className="segments" aria-label={strings.library.chips.label}>
          {LIBRARY_CHIPS.map((entry) => (
            <li key={entry.chip}>
              <ActionButton
                action="library-browse.filter.select"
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
        <div className="row filters">
          {chip !== 'playlists' && (
            <search>
              <form onSubmit={submit} className="filter">
                <Icon name="search" size={GLYPH_PX} />
                <label htmlFor={`${ids}-q`} className="sr-only">
                  {strings.library.search.field.label}
                </label>
                <input
                  id={`${ids}-q`}
                  type="search"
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
                  <ActionButton
                    action="library-browse.query.clear"
                    className="btn btn-quiet btn-sm"
                    onAct={onClear}
                  >
                    {strings.library.search.clear.action}
                  </ActionButton>
                )}
              </form>
            </search>
          )}
          <div className="filter">
            <Icon name="sort" size={GLYPH_PX} />
            <label htmlFor={`${ids}-sort`} className="sr-only">
              {strings.library.sort.field.title}
            </label>
            <select
              id={`${ids}-sort`}
              value={sort}
              onChange={(event) => {
                const picked = sortOptionsOf(chip).find(
                  (option) => option.sort === event.target.value,
                );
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
      </div>
      {hint !== null && (
        <p id={`${ids}-hint`} className="caption">
          {hint}
        </p>
      )}
    </div>
  );
}
