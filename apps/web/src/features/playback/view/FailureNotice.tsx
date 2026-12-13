import { failureMessage } from '@features/playback/core/display';
import type { PlayFailure } from '@features/playback/ports/player';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface FailureNoticeProps {
  failure: PlayFailure;
  onRetry: () => void;
}

export function UnavailableNotice() {
  return (
    <div role="status" className="notice">
      <p className="alert">{strings.playback.current.unavailable.status}</p>
    </div>
  );
}

export function FailureNotice({ failure, onRetry }: FailureNoticeProps) {
  return (
    <div role="alert" className="notice">
      <p className="alert">{failureMessage(failure)}</p>
      <ActionButton action="player-ui.playback.retry" className="button" onAct={onRetry}>
        {strings.common.retry.action}
      </ActionButton>
    </div>
  );
}
