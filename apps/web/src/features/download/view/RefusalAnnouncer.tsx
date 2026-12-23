import { spokenRefusal } from '@features/download/core/retry';
import { useDownloads } from '@features/download/view/DownloadsProvider';
import { useDock } from '@features/download/view/dockContext';
import { useEffect, useState } from 'react';

interface RefusalLineProps {
  words: string;
  alreadySaid: string | undefined;
}

function RefusalLine({ words, alreadySaid }: RefusalLineProps) {
  const [saidElsewhere] = useState(alreadySaid);
  return (
    <p role="alert" className="sr-only">
      {words === saidElsewhere ? '' : words}
    </p>
  );
}

export function RefusalAnnouncer() {
  const { items, now } = useDownloads();
  const { saidRefusals } = useDock();
  const lines = items.flatMap(({ trackId, error }) => {
    if (error?.kind !== 'download' || error.refusal === null) return [];
    return [{ trackId, words: spokenRefusal(error.refusal, now) }];
  });

  useEffect(() => {
    saidRefusals.clear();
    for (const { trackId, words } of lines) saidRefusals.set(trackId, words);
  });

  return lines.map(({ trackId, words }) => (
    <RefusalLine key={trackId} words={words} alreadySaid={saidRefusals.get(trackId)} />
  ));
}
