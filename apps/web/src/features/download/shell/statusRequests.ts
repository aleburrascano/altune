import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';

const AT_ONCE = 6;

export type ReadStatus = (trackId: string) => Promise<TrackStatusReport>;

export interface StatusRequests {
  readonly status: ReadStatus;
  readonly stop: () => void;
}

export function createStatusRequests(acquisition: AcquisitionPort): StatusRequests {
  const waiting: (() => void)[] = [];
  let sent = 0;

  function next(): void {
    if (sent === AT_ONCE) return;
    const send = waiting.shift();
    if (send === undefined) return;
    sent += 1;
    send();
  }

  return {
    status: async (trackId) => {
      await new Promise<void>((send) => {
        waiting.push(send);
        next();
      });
      try {
        return await acquisition.status(trackId);
      } finally {
        sent -= 1;
        next();
      }
    },
    stop: () => {
      waiting.length = 0;
    },
  };
}
