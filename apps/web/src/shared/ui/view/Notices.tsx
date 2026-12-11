import { strings } from '@generated/strings';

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
  onRetry: () => void;
}

export function RetryNotice({ text, onRetry }: RetryNoticeProps) {
  return (
    <div role="alert" className="notice">
      <p className="alert">{text}</p>
      <button type="button" className="button" onClick={onRetry}>
        {strings.common.retry.action}
      </button>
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
