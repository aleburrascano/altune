import type { RetryRefusal } from '@features/download/core/retry';
import { refusalText } from '@features/download/core/retry';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { beginRetryTapped, holdStarted, useTelemetry } from '@shared/telemetry';

interface RetryButtonProps {
  entry: ShownDownload;
  refusal: RetryRefusal | null;
  spoken: boolean;
  focusHome: () => void;
}

export function RetryButton({ entry, refusal, spoken, focusHome }: RetryButtonProps) {
  const controls = useFocusHome<HTMLDivElement>(focusHome);
  const service = useDownloadsService();
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  const retrying = entry.phase === 'retrying';
  return (
    <div ref={controls} className="hit-controls">
      <ActionButton
        action="acquisition.track.retry"
        className="link"
        aria-label={trackWords(entry.title).retry}
        aria-disabled={retrying}
        onGuardedAct={() => {
          if (retrying) return;
          perform(
            'acquisition.track.retry',
            holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), entry.trackId),
          );
          void service.retry(entry.trackId);
        }}
      >
        {retrying ? strings.download.retry.pending.status : strings.download.retry.action}
      </ActionButton>
      {refusal !== null && (
        <p role={spoken ? 'alert' : undefined} className="alert">
          {refusalText(refusal)}
        </p>
      )}
    </div>
  );
}
