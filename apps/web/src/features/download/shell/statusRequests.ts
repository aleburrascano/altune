import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { AcquisitionPort, DownloadLog } from '@features/download/ports/downloadPorts';

const AT_ONCE = 6;

export interface StatusQuestion {
  readonly trackId: string;
  readonly onAnswer: (report: TrackStatusReport) => void;
  readonly onError: (error: unknown) => void;
}

export interface StatusRequestsDeps {
  readonly acquisition: AcquisitionPort;
  readonly log: DownloadLog;
  readonly isOver: () => boolean;
  readonly nextCheck: () => StatusQuestion | null;
}

export interface StatusRequests {
  readonly askFirst: (question: StatusQuestion) => void;
  readonly sendNext: () => void;
}

export function createStatusRequests(deps: StatusRequestsDeps): StatusRequests {
  const { acquisition, log, isOver, nextCheck } = deps;
  const first: StatusQuestion[] = [];
  let sent = 0;

  async function replyTo({ trackId, onAnswer, onError }: StatusQuestion): Promise<() => void> {
    try {
      const report = await acquisition.status(trackId, isOver);
      return () => {
        onAnswer(report);
      };
    } catch (error) {
      return () => {
        onError(error);
      };
    }
  }

  async function send(question: StatusQuestion): Promise<void> {
    const takeIn = await replyTo(question);
    sent -= 1;
    try {
      if (!isOver()) takeIn();
    } catch (error) {
      if (!isOver())
        log.warn(`[download] taking in the status of track ${question.trackId} failed`, error);
    } finally {
      sendNext();
    }
  }

  function sendNext(): void {
    while (sent < AT_ONCE && !isOver()) {
      const question = first.shift() ?? nextCheck();
      if (question === null) return;
      sent += 1;
      void send(question);
    }
  }

  return {
    askFirst: (question) => {
      first.push(question);
      sendNext();
    },
    sendNext,
  };
}
