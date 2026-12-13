import { Icon } from '@shared/icons';
import type { ReactNode } from 'react';
import { useId } from 'react';

const OUTCOME_ICON_PX = 16;

interface SettingSectionProps {
  title: string;
  children: ReactNode;
}

export function SettingSection({ title, children }: SettingSectionProps) {
  const titleId = useId();
  return (
    <section className="set-section" aria-labelledby={titleId}>
      <h2 id={titleId}>{title}</h2>
      {children}
    </section>
  );
}

interface SettingRowProps {
  label: string;
  labelId: string;
  helpId: string;
  help: string | undefined;
  labelFor?: string;
  outcome?: ReactNode;
  children: ReactNode;
}

export function SettingRow({
  label,
  labelId,
  helpId,
  help,
  labelFor,
  outcome,
  children,
}: SettingRowProps) {
  return (
    <div className="set-row">
      <div className="set-text">
        {labelFor === undefined ? (
          <p className="label" id={labelId}>
            {label}
          </p>
        ) : (
          <label className="label" id={labelId} htmlFor={labelFor}>
            {label}
          </label>
        )}
        {help !== undefined && (
          <p className="set-help" id={helpId}>
            {help}
          </p>
        )}
        {outcome}
      </div>
      <div className="set-control">{children}</div>
    </div>
  );
}

interface SettingOutcomeProps {
  failure: string | null;
  notice: string | null;
}

export function SettingOutcome({ failure, notice }: SettingOutcomeProps) {
  return (
    <>
      <p role="status" className={notice === null ? 'set-result' : 'set-result ok'}>
        {notice !== null && (
          <>
            <Icon name="checkCircle" size={OUTCOME_ICON_PX} />
            <span>{notice}</span>
          </>
        )}
      </p>
      {failure !== null && (
        <p role="alert" className="set-result bad">
          <Icon name="errorCircle" size={OUTCOME_ICON_PX} />
          <span>{failure}</span>
        </p>
      )}
    </>
  );
}

interface RowIds {
  readonly labelId: string;
  readonly helpId: string;
}

export function useRowIds(): RowIds {
  const base = useId();
  return { labelId: `${base}-label`, helpId: `${base}-help` };
}
