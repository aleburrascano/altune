import type { RowRefusal } from '@features/download/core/retry';
import { isWaitOver, refusalText } from '@features/download/core/retry';
import { useDownloads } from '@features/download/view/DownloadsProvider';

interface RefusalWordsProps {
  refusal: RowRefusal;
}

export function RefusalWords({ refusal }: RefusalWordsProps) {
  const { now } = useDownloads();
  const isWait = typeof refusal !== 'string';
  const tone = isWaitOver(refusal, now) ? 'dl-reason' : 'alert';
  return <p className={isWait ? `${tone} dl-wait` : tone}>{refusalText(refusal, now)}</p>;
}
