import type { ShownDownload } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { useFocusRow } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { beginRetryTapped, holdStarted, useTelemetry } from '@shared/telemetry';

interface RetryButtonProps {
  item: ShownDownload;
}

export function RetryButton({ item }: RetryButtonProps) {
  const service = useDownloadsService();
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  const button = useFocusRow<HTMLSpanElement>();
  const retrying = item.phase === 'retrying';
  return (
    <span ref={button}>
      <ActionButton
        action="acquisition.track.retry"
        className="link"
        aria-label={trackWords(item.title).retry}
        aria-disabled={retrying}
        onGuardedAct={() => {
          if (retrying) return;
          perform(
            'acquisition.track.retry',
            holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), item.trackId),
          );
          void service.retry(item.trackId);
        }}
      >
        {retrying ? strings.download.retry.pending.status : strings.download.retry.action}
      </ActionButton>
    </span>
  );
}
