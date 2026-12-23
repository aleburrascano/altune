import { deriveBarDisplay, spokenSummary } from '@features/download/core/barDisplay';
import { useDownloads, useDownloadsService } from '@features/download/view/DownloadsProvider';
import { ListControlContext } from '@features/download/view/ListControl';
import { DownloadsSheet } from '@features/download/view/ListSheet';
import { strings } from '@generated/strings';
import type { ReactNode } from 'react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

interface DownloadsDockProps {
  children: ReactNode;
}

export function DownloadsDock({ children }: DownloadsDockProps) {
  const service = useDownloadsService();
  const { items, interrupted } = useDownloads();
  const [open, setOpen] = useState(false);
  const hasItems = items.length > 0;
  const status = useRef<HTMLParagraphElement>(null);
  const focusHome = useCallback(() => status.current?.focus(), []);
  const control = useMemo(
    () => ({
      isOpen: open,
      openList: () => {
        setOpen(true);
      },
      focusHome,
    }),
    [open, focusHome],
  );

  useEffect(() => service.connect(), [service]);
  useEffect(() => {
    if (!hasItems) setOpen(false);
  }, [hasItems]);

  const summary = spokenSummary(deriveBarDisplay(items));
  const interruption = interrupted ? ` ${strings.download.bar.interrupted.status}` : '';
  return (
    <ListControlContext.Provider value={control}>
      <p ref={status} role="status" tabIndex={-1} className="sr-only">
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
