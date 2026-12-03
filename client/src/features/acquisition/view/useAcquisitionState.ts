import { useStore } from 'zustand';

import type { TrackId } from '@shared/catalog';
import type { DownloadEntry, DownloadPhase } from '@features/acquisition/core/downloadStore';
import { useAcquisition } from '@features/acquisition/view/AcquisitionProvider';

export function useDownloadPhase(trackId: TrackId): DownloadPhase | undefined {
  return useStore(useAcquisition().downloads, (s) => s.entries[trackId]?.phase);
}

export function useActiveDownloadItems(): DownloadEntry[] {
  const entries = useStore(useAcquisition().downloads, (s) => s.entries);
  return Object.values(entries).sort((a, b) => a.trackId.localeCompare(b.trackId));
}
