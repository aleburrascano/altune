import { spokenWait } from '@features/download/core/retry';
import { useDownloads } from '@features/download/view/DownloadsProvider';

export function WaitAnnouncer() {
  const { items, now } = useDownloads();
  return items.map(({ trackId, error }) => {
    if (error?.kind !== 'download' || error.refusal === null) return null;
    if (typeof error.refusal === 'string') return null;
    return (
      <p key={trackId} role="alert" className="sr-only">
        {spokenWait(error.refusal, now)}
      </p>
    );
  });
}
