import { spokenWait } from '@features/download/core/retry';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { useDock } from '@features/download/view/dockContext';
import { useEffect, useState } from 'react';

interface WaitLineProps {
  words: string;
  alreadySaid: string | undefined;
}

function WaitLine({ words, alreadySaid }: WaitLineProps) {
  const [saidElsewhere] = useState(alreadySaid);
  return (
    <p role="alert" className="sr-only">
      {words === saidElsewhere ? '' : words}
    </p>
  );
}

export function WaitAnnouncer() {
  const { items, now } = useDownloads();
  const { saidWaits } = useDock();
  const lines = items.flatMap(({ trackId, error }) => {
    if (error?.kind !== 'download' || error.refusal === null) return [];
    if (typeof error.refusal === 'string') return [];
    return [{ trackId, words: spokenWait(error.refusal, now) }];
  });

  useEffect(() => {
    saidWaits.clear();
    for (const { trackId, words } of lines) saidWaits.set(trackId, words);
  });

  return lines.map(({ trackId, words }) => (
    <WaitLine key={trackId} words={words} alreadySaid={saidWaits.get(trackId)} />
  ));
}
