import { failureMessage } from '@features/playback/core/display';
import type { PlayFailure } from '@features/playback/ports/player';
import { strings } from '@generated/strings';

interface FailureNoticeProps {
  failure: PlayFailure;
  onRetry: () => void;
}

export function FailureNotice({ failure, onRetry }: FailureNoticeProps) {
  return (
    <div role="alert" className="notice">
      <p className="alert">{failureMessage(failure)}</p>
      <button type="button" className="button" onClick={onRetry}>
        {strings.common.retry.action}
      </button>
    </div>
  );
}
