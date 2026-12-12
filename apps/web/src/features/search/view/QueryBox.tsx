import { suggestionLabel } from '@features/search/core/display';
import type { Suggestion } from '@features/search/core/hit';
import { MAX_QUERY_LENGTH } from '@features/search/core/searchQuery';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { FormEvent, KeyboardEvent } from 'react';
import { useId, useState } from 'react';

const NO_ACTIVE_OPTION = -1;

interface SearchBoxProps {
  value: string;
  hint: string | null;
  suggestions: readonly Suggestion[];
  onChange: (text: string) => void;
  onSubmit: () => void;
  onPick: (text: string) => void;
  onClear: () => void;
}

function nextIndex(current: number, count: number, step: 'down' | 'up'): number {
  if (step === 'down') return (current + 1) % count;
  return current <= 0 ? count - 1 : current - 1;
}

export function SearchBox({
  value,
  hint,
  suggestions,
  onChange,
  onSubmit,
  onPick,
  onClear,
}: SearchBoxProps) {
  const ids = useId();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(NO_ACTIVE_OPTION);
  const showing = open && suggestions.length > 0;
  const listId = `${ids}-suggestions`;
  const hintId = `${ids}-hint`;

  function close(): void {
    setOpen(false);
    setActive(NO_ACTIVE_OPTION);
  }

  function pick(text: string): void {
    close();
    onPick(text);
  }

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    close();
    onSubmit();
  }

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>): void {
    const chosen = suggestions[active];
    if (event.key === 'Escape' && showing) {
      event.preventDefault();
      close();
    } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      setOpen(true);
      if (suggestions.length > 0) {
        setActive(nextIndex(active, suggestions.length, event.key === 'ArrowDown' ? 'down' : 'up'));
      }
    } else if (event.key === 'Enter' && showing && chosen !== undefined) {
      event.preventDefault();
      pick(chosen.text);
    }
  }

  return (
    <search>
      <form onSubmit={submit} className="search-box grid gap-1">
        <label htmlFor={`${ids}-input`} className="sr-only">
          {strings.search.query.field.label}
        </label>
        <div className="search-field">
          <input
            id={`${ids}-input`}
            type="text"
            role="combobox"
            aria-expanded={showing}
            aria-controls={showing ? listId : undefined}
            aria-autocomplete="list"
            aria-activedescendant={
              showing && active >= 0 ? `${ids}-option-${String(active)}` : undefined
            }
            aria-describedby={hint === null ? undefined : hintId}
            autoComplete="off"
            enterKeyHint="search"
            maxLength={MAX_QUERY_LENGTH}
            placeholder={strings.search.query.placeholder}
            value={value}
            className="field"
            onChange={(event) => {
              setOpen(true);
              setActive(NO_ACTIVE_OPTION);
              onChange(event.target.value);
            }}
            onFocus={() => {
              setOpen(true);
            }}
            onBlur={close}
            onKeyDown={onKeyDown}
          />
          {value !== '' && (
            <ActionButton
              action="discover.query.clear"
              className="button"
              onAct={() => {
                close();
                onClear();
              }}
            >
              {strings.search.query.clear.action}
            </ActionButton>
          )}
        </div>
        {hint !== null && (
          <p id={hintId} className="muted result-line">
            {hint}
          </p>
        )}
        {showing && (
          <div
            id={listId}
            role="listbox"
            aria-label={strings.search.suggestions.label}
            className="suggestions"
          >
            {suggestions.map((suggestion, index) => (
              <ActionButton
                key={`${suggestion.kind}-${suggestion.text}`}
                action="discover.suggestion.pick"
                id={`${ids}-option-${String(index)}`}
                role="option"
                aria-selected={index === active}
                tabIndex={-1}
                className="suggestion"
                onMouseDown={(event) => {
                  event.preventDefault();
                }}
                onGuardedAct={() => {
                  pick(suggestion.text);
                }}
              >
                <span>{suggestion.text}</span>
                <span className="muted result-line">{suggestionLabel(suggestion.kind)}</span>
              </ActionButton>
            ))}
          </div>
        )}
      </form>
    </search>
  );
}
