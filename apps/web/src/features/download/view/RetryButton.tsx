import type { DownloadEntry } from '@features/download/core/lifecycle';
import { refusalText } from '@features/download/core/retry';
import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { failureReason } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';

interface RetryButtonProps {
  entry: DownloadEntry;
}

export function RetryButton({ entry }: RetryButtonProps) {
  const service = useDownloadsService();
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
      <button
        type="button"
        className="button"
        aria-label={label}
        disabled={retry.isPending}
        onClick={() => {
          if (!retry.isPending) retry.mutate();
        }}
      >
        {retry.isPending ? strings.download.retry.pending.status : strings.download.retry.action}
      </button>
      {message !== null && (
        <p role="alert" className="alert">
          {message}
        </p>
      )}
    </div>
  );
}
