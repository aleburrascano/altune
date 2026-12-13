import { Icon } from '@shared/icons';
import { useId } from 'react';

type FieldAutoComplete = 'email' | 'current-password' | 'new-password';

const PROBLEM_ICON_PX = 16;

interface FormFieldProps {
  label: string;
  type: 'email' | 'password';
  autoComplete: FieldAutoComplete;
  value: string;
  problem: string | null;
  hint?: string;
  onChange: (value: string) => void;
}

export function FormField({
  label,
  type,
  autoComplete,
  value,
  problem,
  hint,
  onChange,
}: FormFieldProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  const problemId = `${id}-problem`;
  const describedBy = [hint === undefined ? null : hintId, problem === null ? null : problemId]
    .filter((part) => part !== null)
    .join(' ');
  return (
    <div className="form-field">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        type={type}
        autoComplete={autoComplete}
        value={value}
        onChange={(event) => {
          onChange(event.target.value);
        }}
        aria-invalid={problem !== null}
        aria-describedby={describedBy === '' ? undefined : describedBy}
        className="input"
      />
      {hint !== undefined && (
        <p id={hintId} className="hint">
          {hint}
        </p>
      )}
      {problem !== null && (
        <p id={problemId} className="problem field-problem">
          <Icon name="errorCircle" size={PROBLEM_ICON_PX} />
          <span>{problem}</span>
        </p>
      )}
    </div>
  );
}
