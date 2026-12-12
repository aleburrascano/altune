import type { DownloadEntry } from '@features/download/core/lifecycle';
import { refusalText } from '@features/download/core/retry';
import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { beginRetryTapped, holdStarted, useTelemetry } from '@shared/telemetry';
import { failureReason } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';

interface RetryButtonProps {
  entry: DownloadEntry;
}

export function RetryButton({ entry }: RetryButtonProps) {
  const service = useDownloadsService();
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  const label =
    entry.title === null
      ? strings.download.retry.untitled.label
      : strings.download.retry.label({ title: entry.title });
  const retry = useMutation({ mutationFn: () => service.retry(entry.trackId) });
  const refused = retry.data?.kind === 'refused' ? refusalText(retry.data.refusal) : null;
  const failed = retry.isError
    ? strings.download.retry.failed({ reason: failureReason(failureKindOf(retry.error)) })
    : null;
  const message = refused ?? failed;
  return (
    <div className="hit-controls">
      <ActionButton
        action="acquisition.track.retry"
        className="button"
        aria-label={label}
        disabled={retry.isPending}
        onGuardedAct={() => {
          if (retry.isPending) return;
          perform(
            'acquisition.track.retry',
            holdStarted(telemetry, beginRetryTapped(telemetry.journeyEnv), entry.trackId),
          );
          retry.mutate();
        }}
      >
        {retry.isPending ? strings.download.retry.pending.status : strings.download.retry.action}
      </ActionButton>
      {message !== null && (
        <p role="alert" className="alert">
          {message}
        </p>
      )}
    </div>
  );
}
