import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';

const AT_ONCE = 6;
const MOST_WAITING = 256;

export interface StatusQuestion {
  readonly trackId: string;
  readonly onAnswer: (report: TrackStatusReport) => void;
  readonly onError: (error: unknown) => void;
}

interface StatusRequestsDeps {
  readonly acquisition: AcquisitionPort;
  readonly isOver: () => boolean;
  readonly nextCheck: () => StatusQuestion | null;
}

interface StatusRequests {
  readonly askFirst: (question: StatusQuestion) => void;
  readonly sendNext: () => void;
}

export function createStatusRequests(deps: StatusRequestsDeps): StatusRequests {
  const { acquisition, isOver, nextCheck } = deps;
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
    if (!isOver()) takeIn();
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

  function dropOldest(): void {
    first.shift()?.onError(new Error(`more than ${String(MOST_WAITING)} status questions wait`));
  }

  return {
    askFirst: (question) => {
      first.push(question);
      sendNext();
      if (first.length > MOST_WAITING) dropOldest();
    },
    sendNext,
  };
}
