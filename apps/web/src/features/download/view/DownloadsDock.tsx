import { useEffect, useState } from 'react';
import { deriveBarDisplay } from '@features/download/core/barDisplay';
import { DownloadsBar } from '@features/download/view/DownloadsBar';
import { useDownloads, useDownloadsService } from '@features/download/view/DownloadsProvider';
import { DownloadsSheet } from '@features/download/view/DownloadsSheet';

export function DownloadsDock() {
  const service = useDownloadsService();
  const { items, stream } = useDownloads();
  const [open, setOpen] = useState(false);
  const hasItems = items.length > 0;

  useEffect(() => service.connect(), [service]);
  useEffect(() => {
    if (!hasItems) setOpen(false);
  }, [hasItems]);

  const display = deriveBarDisplay(items);
  return (
    <div className="downloads-dock">
      <p role="status" className="sr-only">
        {hasItems ? `${display.heading}. ${display.label}` : ''}
      </p>
      {stream === 'down' && (
        <p role="status" className="muted downloads-notice">
          Live download updates are interrupted. Reconnecting…
        </p>
      )}
      {hasItems && (
        <DownloadsBar
          items={items}
          onOpen={() => {
            setOpen(true);
          }}
        />
      )}
      {open && hasItems && (
        <DownloadsSheet
          items={items}
          onClose={() => {
            setOpen(false);
          }}
        />
      )}
    </div>
  );
}
