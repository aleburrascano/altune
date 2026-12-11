import type { DownloadEntry } from '@features/download/core/lifecycle';
import { refusalText } from '@features/download/core/retry';
import { useDownloadsService } from '@features/download/view/DownloadsProvider';
import { failureKindOf } from '@shared/failure';
import { failureText } from '@shared/ui';
import { useMutation } from '@tanstack/react-query';

interface RetryButtonProps {
  entry: DownloadEntry;
}

export function RetryButton({ entry }: RetryButtonProps) {
  const service = useDownloadsService();
  const label = entry.title ?? 'this track';
  const retry = useMutation({ mutationFn: () => service.retry(entry.trackId) });
  const refused = retry.data?.kind === 'refused' ? refusalText(retry.data.refusal) : null;
  const failed = retry.isError
    ? failureText('retry the download', failureKindOf(retry.error))
    : null;
  const message = refused ?? failed;
  return (
    <div className="hit-controls">
      <button
        type="button"
        className="button"
        aria-label={`Retry downloading ${label}`}
        disabled={retry.isPending}
        onClick={() => {
          if (!retry.isPending) retry.mutate();
        }}
      >
        {retry.isPending ? 'Retrying…' : 'Retry'}
      </button>
      {message !== null && (
        <p role="alert" className="alert">
          {message}
        </p>
      )}
    </div>
  );
}
