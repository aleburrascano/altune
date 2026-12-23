import type { ShownDownload, ShownError } from '@features/download/core/shownDownloads';
import { errorText, offersRetry, showsReason } from '@features/download/core/shownDownloads';
import { DismissButton } from '@features/download/view/DismissButton';
import { RefusalWords } from '@features/download/view/RefusalWords';
import { RetryButton } from '@features/download/view/RetryButton';
import { useFocusHome } from '@features/download/view/useFocusHome';

interface DownloadErrorProps {
  item: ShownDownload;
  error: ShownError;
  focusHome: () => void;
}

export function DownloadError({ item, error, focusHome }: DownloadErrorProps) {
  const controls = useFocusHome<HTMLDivElement>(focusHome);
  const refusal = error.kind === 'download' ? error.refusal : null;
  return (
    <>
      {showsReason(item) && <p className="dl-reason">{errorText(error)}</p>}
      <div ref={controls} className="hit-controls">
        {offersRetry(item) && <RetryButton item={item} />}
        <DismissButton item={item} />
        {refusal !== null && <RefusalWords refusal={refusal} />}
      </div>
    </>
  );
}
