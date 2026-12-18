import { suggestionLabel } from '@features/search/core/display';
import type { Suggestion, SuggestionKind } from '@features/search/core/searchQuery';
import { MAX_QUERY_LENGTH } from '@features/search/core/searchQuery';
import { strings } from '@generated/strings';
import { ActionButton, SubmitButton } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import type { FormEvent, KeyboardEvent } from 'react';
import { useId, useState } from 'react';

const NO_ACTIVE_OPTION = -1;
const BOX_ICON_PX = 22;
const OPTION_ICON_PX = 20;

function suggestionIcon(kind: SuggestionKind): IconName {
  switch (kind) {
    case 'artist':
      return 'artist';
    case 'album':
      return 'album';
    case 'track':
      return 'track';
    case 'query':
    case 'other':
      return 'search';
  }
}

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
    <search className="sx-search">
      <form onSubmit={submit} className="sx-field">
        <div className="sx-box">
          <Icon name="search" size={BOX_ICON_PX} />
          <label htmlFor={`${ids}-input`} className="sr-only">
            {strings.search.query.field.label}
          </label>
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
            spellCheck={false}
            enterKeyHint="search"
            maxLength={MAX_QUERY_LENGTH}
            placeholder={strings.search.query.placeholder}
            value={value}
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
              className="btn btn-quiet"
              onAct={() => {
                close();
                onClear();
              }}
            >
              {strings.search.query.clear.action}
            </ActionButton>
          )}
          <SubmitButton className="btn btn-primary">{strings.search.screen.title}</SubmitButton>
        </div>
        {hint !== null && (
          <p id={hintId} className="caption">
            {hint}
          </p>
        )}
        {showing && (
          <div
            id={listId}
            role="listbox"
            aria-label={strings.search.suggestions.label}
            className="sx-suggest"
          >
            {suggestions.map((suggestion, index) => (
              <ActionButton
                key={`${suggestion.kind}-${suggestion.text}`}
                action="discover.suggestion.pick"
                id={`${ids}-option-${String(index)}`}
                role="option"
                aria-selected={index === active}
                tabIndex={-1}
                onMouseDown={(event) => {
                  event.preventDefault();
                }}
                onGuardedAct={() => {
                  pick(suggestion.text);
                }}
              >
                <Icon name={suggestionIcon(suggestion.kind)} size={OPTION_ICON_PX} />
                <span className="ellipsis">{suggestion.text}</span>
                <span className="sg-kind">{suggestionLabel(suggestion.kind)}</span>
              </ActionButton>
            ))}
          </div>
        )}
      </form>
    </search>
  );
}
