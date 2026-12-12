import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import type { ActionName } from '@shared/telemetry';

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
      {failure !== null && (
        <p role="alert" className="alert">
          {failure}
        </p>
      )}
    </>
  );
}

interface RetryNoticeProps {
  text: string;
  action: ActionName;
  onRetry: () => void;
}

export function RetryNotice({ text, action, onRetry }: RetryNoticeProps) {
  return (
    <div role="alert" className="notice">
      <p className="alert">{text}</p>
      <ActionButton action={action} className="button" onAct={onRetry}>
        {strings.common.retry.action}
      </ActionButton>
    </div>
  );
}

interface LoadingProps {
  label: string;
}

export function Loading({ label }: LoadingProps) {
  return (
    <p role="status" aria-busy="true" className="muted">
      {label}
    </p>
  );
}
