import type { FailedAction } from '@features/search/view/useFailedActions';
import { Notice } from '@shared/ui';

interface FailedActionNoticesProps {
  failed: readonly FailedAction[];
}

export function FailedActionNotices({ failed }: FailedActionNoticesProps) {
  return failed.map((action) => (
    <Notice key={action.key} kind="bad">
      {action.text}
    </Notice>
  ));
}
