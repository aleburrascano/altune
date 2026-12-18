import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import type { ActionName } from '@shared/telemetry';
import { failureReason, Notice } from '@shared/ui';

interface UnreleasedUnavailableProps {
  error: unknown;
  action: ActionName;
  onRetry: () => void;
}

export function UnreleasedUnavailable({ error, action, onRetry }: UnreleasedUnavailableProps) {
  return (
    <Notice
      kind="warn"
      action={
        <ActionButton action={action} className="btn btn-sm" onAct={onRetry}>
          {strings.common.retry.action}
        </ActionButton>
      }
    >
      {strings.search.unreleased.load.failed({ reason: failureReason(failureKindOf(error)) })}
    </Notice>
  );
}
