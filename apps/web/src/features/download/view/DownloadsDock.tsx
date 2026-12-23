import { barDisplayOf, spokenSummary } from '@features/download/core/barDisplay';
import { useDownloads, useDownloadsService } from '@features/download/view/DownloadsProvider';
import { DockContext } from '@features/download/view/dockContext';
import { ListSheet } from '@features/download/view/ListSheet';
import { RefusalAnnouncer } from '@features/download/view/RefusalAnnouncer';
import { strings } from '@generated/strings';
import type { ReactNode } from 'react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

interface DownloadsDockProps {
  children: ReactNode;
}

export function DownloadsDock({ children }: DownloadsDockProps) {
  const service = useDownloadsService();
  const { items, interrupted, hasMore } = useDownloads();
  const [isOpen, setOpen] = useState(false);
  const [saidRefusals] = useState(() => new Map<string, string>());
  const status = useRef<HTMLParagraphElement>(null);
  const focusHome = useCallback(() => status.current?.focus(), []);
  const display = useMemo(() => barDisplayOf(items, hasMore ? 'part' : 'whole'), [items, hasMore]);
  const dock = useMemo(
    () => ({
      display,
      isOpen,
      saidRefusals,
      openList: () => {
        setOpen(true);
      },
      focusHome,
    }),
    [display, isOpen, saidRefusals, focusHome],
  );

  useEffect(() => service.connect(), [service]);
  if (isOpen && display === null) setOpen(false);

  const summary = display === null ? '' : spokenSummary(display);
  return (
    <DockContext.Provider value={dock}>
      <p ref={status} role="status" tabIndex={-1} className="sr-only">
        {interrupted ? `${summary} ${strings.download.bar.interrupted.status}` : summary}
      </p>
      {!isOpen && <RefusalAnnouncer />}
      {children}
      {isOpen && (
        <ListSheet
          onClose={() => {
            setOpen(false);
          }}
        />
      )}
    </DockContext.Provider>
  );
}
