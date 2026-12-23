import type { ShownDownload, ShownError } from '@features/download/core/shownDownloads';
import { errorText, showsReason } from '@features/download/core/shownDownloads';
import { RetryButton } from '@features/download/view/RetryButton';

interface DownloadErrorProps {
  item: ShownDownload;
  error: ShownError;
  focusHome: () => void;
}

export function DownloadError({ item, error, focusHome }: DownloadErrorProps) {
  return (
    <>
      {showsReason(item) && <p className="dl-reason">{errorText(error)}</p>}
      {error.kind === 'download' && (
        <RetryButton item={item} refusal={error.refusal} focusHome={focusHome} />
      )}
    </>
  );
}
