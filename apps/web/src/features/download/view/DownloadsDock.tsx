import { deriveBarDisplay } from '@features/download/core/barDisplay';
import { useDownloads, useDownloadsService } from '@features/download/view/DownloadsProvider';
import { ListControlContext } from '@features/download/view/ListControl';
import { DownloadsSheet } from '@features/download/view/ListSheet';
import { strings } from '@generated/strings';
import type { ReactNode } from 'react';
import { useEffect, useMemo, useState } from 'react';

interface DownloadsDockProps {
  children: ReactNode;
}

export function DownloadsDock({ children }: DownloadsDockProps) {
  const service = useDownloadsService();
  const { items, interrupted } = useDownloads();
  const [open, setOpen] = useState(false);
  const hasItems = items.length > 0;
  const control = useMemo(
    () => ({
      isOpen: open,
      openList: () => {
        setOpen(true);
      },
    }),
    [open],
  );

  useEffect(() => service.connect(), [service]);
  useEffect(() => {
    if (!hasItems) setOpen(false);
  }, [hasItems]);

  const display = deriveBarDisplay(items);
  const summary = strings.download.bar.summary.label({
    heading: display.heading,
    phase: display.label,
  });
  const interruption = interrupted ? ` ${strings.download.bar.interrupted.status}` : '';
  return (
    <ListControlContext.Provider value={control}>
      <p role="status" className="sr-only">
        {hasItems ? summary + interruption : ''}
      </p>
      {children}
      {open && hasItems && (
        <DownloadsSheet
          items={items}
          onClose={() => {
            setOpen(false);
          }}
        />
      )}
    </ListControlContext.Provider>
  );
}
