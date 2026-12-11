import { deriveBarDisplay } from '@features/download/core/barDisplay';
import { useDownloads, useDownloadsService } from '@features/download/view/DownloadsProvider';
import { DownloadsSheet } from '@features/download/view/ListSheet';
import { DownloadsBar } from '@features/download/view/ProgressBar';
import { strings } from '@generated/strings';
import { useEffect, useState } from 'react';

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
        {hasItems
          ? strings.download.bar.summary.label({ heading: display.heading, phase: display.label })
          : ''}
      </p>
      {stream === 'down' && (
        <p role="status" className="muted downloads-notice">
          {strings.download.bar.interrupted.status}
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
