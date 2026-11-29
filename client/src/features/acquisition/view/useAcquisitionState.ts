import { useMemo } from 'react';

import type { TrackId, TrackStatus } from '@shared/catalog';
import type { DownloadEntry, DownloadPhase } from '@features/acquisition/core/downloadStore';
import { phaseLabel } from '@features/acquisition/core/stagePhase';
import { useAcquisition } from '@features/acquisition/view/AcquisitionProvider';

export function useTrackStatus(trackId: TrackId | null): TrackStatus | undefined {
  return useAcquisition().trackStatus((s) => (trackId === null ? undefined : s.statuses[trackId]));
}

export function useTrackIdForIdentity(identity: string | null): TrackId | undefined {
  return useAcquisition().trackStatus((s) =>
    identity === null ? undefined : s.identities[identity],
  );
}

export function useDownloadPhase(trackId: TrackId): DownloadPhase | undefined {
  return useAcquisition().downloads((s) => s.entries[trackId]?.phase);
}

export function useDownloadPhaseLabel(trackId: TrackId): string | undefined {
  const phase = useDownloadPhase(trackId);
  return phase === undefined || phase === 'failed' ? undefined : phaseLabel(phase);
}

export function useActiveDownloadItems(): DownloadEntry[] {
  const entries = useAcquisition().downloads((s) => s.entries);
  return useMemo(
    () => Object.values(entries).sort((a, b) => a.trackId.localeCompare(b.trackId)),
    [entries],
  );
}
