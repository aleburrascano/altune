import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import type { ActionName } from '@shared/telemetry';
import { failureHeading } from '@shared/ui/core/failureHeading';
import type { ReactNode } from 'react';

export type NoticeKind = 'info' | 'ok' | 'warn' | 'bad';

const NOTICE_GLYPH: Record<NoticeKind, IconName> = {
  info: 'recent',
  ok: 'checkCircle',
  warn: 'errorCircle',
  bad: 'errorCircle',
};

const GLYPH_PX = 18;

interface NoticeProps {
  kind: NoticeKind;
  children: ReactNode;
  action?: ReactNode;
  heading?: string | null;
}

export function Notice({ kind, children, action, heading = null }: NoticeProps) {
  return (
    <div role={kind === 'bad' ? 'alert' : undefined} className={`notice ${kind}`}>
      <Icon name={NOTICE_GLYPH[kind]} size={GLYPH_PX} />
      <div className="notice-body">
        {heading !== null && <strong>{heading}</strong>}
        <NoticeText>{children}</NoticeText>
        {action !== undefined && <div>{action}</div>}
      </div>
    </div>
  );
}

interface NoticeTextProps {
  children: ReactNode;
}

function NoticeText({ children }: NoticeTextProps) {
  if (typeof children !== 'string' || !children.includes('\n')) return <span>{children}</span>;
  const [head = '', ...lines] = children.split('\n');
  return (
    <>
      <span>{head}</span>
      <ul className="notice-lines">
        {lines.map((line) => (
          <li key={line}>{line}</li>
        ))}
      </ul>
    </>
  );
}

interface ActionMessagesProps {
  failure: string | null;
  notice: string | null;
}

export function ActionMessages({ failure, notice }: ActionMessagesProps) {
  return (
    <>
      <p role="status" className="muted">
        {notice}
      </p>
      {failure !== null && <Notice kind="bad">{failure}</Notice>}
    </>
  );
}

interface RetryNoticeProps {
  text: string;
  action: ActionName;
  onRetry: () => void;
  error?: unknown;
}

export function RetryNotice({ text, action, onRetry, error }: RetryNoticeProps) {
  return (
    <Notice
      kind="bad"
      heading={failureHeading(error)}
      action={
        <ActionButton action={action} className="btn btn-sm" onAct={onRetry}>
          <Icon name="retry" size={16} />
          {strings.common.retry.action}
        </ActionButton>
      }
    >
      {text}
    </Notice>
  );
}

interface LoadingProps {
  label: string;
}

export function Loading({ label }: LoadingProps) {
  return (
    <p role="status" aria-busy="true" className="loading">
      <span className="spin">
        <Icon name="retry" size={16} />
      </span>
      {label}
    </p>
  );
}

interface EmptyStateProps {
  title?: string | undefined;
  children: ReactNode;
  action?: ReactNode;
}

export function EmptyState({ title, children, action }: EmptyStateProps) {
  return (
    <div className="empty">
      {title !== undefined && <h2>{title}</h2>}
      <p>{children}</p>
      {action}
    </div>
  );
}
