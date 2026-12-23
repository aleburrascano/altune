import type { RowRefusal } from '@features/download/core/retry';
import { isWaitOver, refusalText } from '@features/download/core/retry';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { useDownloads, useDownloadsService } from '@features/download/view/DownloadsProvider';
import { useFocusHome } from '@features/download/view/useFocusHome';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { beginRetryTapped, holdStarted, useTelemetry } from '@shared/telemetry';

interface RefusalWordsProps {
  refusal: RowRefusal;
  spoken: boolean;
}

function RefusalWords({ refusal, spoken }: RefusalWordsProps) {
  const { now } = useDownloads();
  const isWait = typeof refusal !== 'string';
  const tone = isWaitOver(refusal, now) ? 'dl-reason' : 'alert';
  return (
    <p role={spoken && !isWait ? 'alert' : undefined} className={isWait ? `${tone} dl-wait` : tone}>
      {refusalText(refusal, now)}
    </p>
  );
}

interface RetryButtonProps {
  item: ShownDownload;
  refusal: RowRefusal | null;
  spoken: boolean;
  focusHome: () => void;
}

export function RetryButton({ item, refusal, spoken, focusHome }: RetryButtonProps) {
  const controls = useFocusHome<HTMLDivElement>(focusHome);
  const service = useDownloadsService();
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  const retrying = item.phase === 'retrying';
  return (
    <div ref={controls} className="hit-controls">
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
      {refusal !== null && <RefusalWords refusal={refusal} spoken={spoken} />}
    </div>
  );
}
