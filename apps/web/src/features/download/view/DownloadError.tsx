import type { ShownDownload, ShownError } from '@features/download/core/shownDownloads';
import { errorText, showsReason } from '@features/download/core/shownDownloads';
import { RetryButton } from '@features/download/view/RetryButton';

interface DownloadErrorProps {
  item: ShownDownload;
  error: ShownError;
  spoken: boolean;
  focusHome: () => void;
}

export function DownloadError({ item, error, spoken, focusHome }: DownloadErrorProps) {
  return (
    <>
      {showsReason(item) && <p className="dl-reason">{errorText(error)}</p>}
      {error.kind === 'download' && (
        <RetryButton item={item} refusal={error.refusal} spoken={spoken} focusHome={focusHome} />
      )}
    </>
  );
}
