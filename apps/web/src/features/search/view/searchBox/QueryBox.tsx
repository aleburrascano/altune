import { MAX_QUERY_LENGTH } from '@features/search/core/searchQuery';
import { strings } from '@generated/strings';
import { ActionButton, SubmitButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { FormEvent } from 'react';
import { useId } from 'react';

const BOX_ICON_PX = 22;

interface QueryBoxProps {
  value: string;
  hint: string | null;
  onChange: (text: string) => void;
  onSubmit: () => void;
  onClear: () => void;
}

export function QueryBox({ value, hint, onChange, onSubmit, onClear }: QueryBoxProps) {
  const ids = useId();
  const hintId = `${ids}-hint`;

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    onSubmit();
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
            type="search"
            aria-describedby={hint === null ? undefined : hintId}
            autoComplete="off"
            spellCheck={false}
            enterKeyHint="search"
            maxLength={MAX_QUERY_LENGTH}
            placeholder={strings.search.query.placeholder}
            value={value}
            onChange={(event) => {
              onChange(event.target.value);
            }}
          />
          {value !== '' && (
            <ActionButton action="discover.query.clear" className="btn btn-quiet" onAct={onClear}>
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
      </form>
    </search>
  );
}
