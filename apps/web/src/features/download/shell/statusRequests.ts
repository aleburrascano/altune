import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';

const AT_ONCE = 6;

export interface StatusQuestion {
  readonly trackId: string;
  readonly onAnswer: (report: TrackStatusReport) => void;
  readonly onError: (error: unknown) => void;
}

export interface StatusRequestsDeps {
  readonly acquisition: AcquisitionPort;
  readonly isOver: () => boolean;
  readonly nextCheck: () => StatusQuestion | null;
}

export interface StatusRequests {
  readonly askFirst: (question: StatusQuestion) => void;
  readonly sendNext: () => void;
}

export function createStatusRequests(deps: StatusRequestsDeps): StatusRequests {
  const { acquisition, isOver, nextCheck } = deps;
  const first: StatusQuestion[] = [];
  let sent = 0;

  async function send({ trackId, onAnswer, onError }: StatusQuestion): Promise<void> {
    try {
      const report = await acquisition.status(trackId);
      if (!isOver()) onAnswer(report);
    } catch (error) {
      if (!isOver()) onError(error);
    }
    sent -= 1;
    sendNext();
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
