import type { ShownDownload, ShownError } from '@features/download/core/shownDownloads';
import { errorText } from '@features/download/core/shownDownloads';
import { RetryButton } from '@features/download/view/RetryButton';

interface DownloadErrorProps {
  item: ShownDownload;
  error: ShownError;
  spoken: boolean;
  focusHome: () => void;
}

export function DownloadError({ item, error, spoken, focusHome }: DownloadErrorProps) {
  const isRefused = error.kind === 'download' && error.refusal !== null;
  return (
    <>
      {!isRefused && <p className="dl-reason">{errorText(error)}</p>}
      {error.kind === 'download' && (
        <RetryButton item={item} refusal={error.refusal} spoken={spoken} focusHome={focusHome} />
      )}
    </>
  );
}
