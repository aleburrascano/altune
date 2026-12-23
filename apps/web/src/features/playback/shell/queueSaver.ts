import type { QueueStatePort, QueueToSave } from '@features/playback/ports/playbackPorts';
import { warn } from '@shared/log';

const SAVE_DELAY_MS = 1500;

export interface QueueSaver {
  request(): void;
  flush(): void;
  dispose(): void;
}

export interface QueueSaverDeps {
  readonly port: Pick<QueueStatePort, 'save'>;
  readonly snapshot: () => QueueToSave | null;
}

export function createQueueSaver({ port, snapshot }: QueueSaverDeps): QueueSaver {
  let timer: ReturnType<typeof setTimeout> | null = null;
  let running = false;
  let dirty = false;
  let account = { lastSaved: '' };

  function stopTimer(): void {
    if (timer !== null) clearTimeout(timer);
    timer = null;
  }

  async function saveOnce(): Promise<void> {
    const queue = snapshot();
    if (queue === null) return;
    const savedFor = account;
    const fingerprint = JSON.stringify(queue);
    if (fingerprint === savedFor.lastSaved) return;
    try {
      await port.save(queue);
      savedFor.lastSaved = fingerprint;
    } catch (error) {
      warn('[playback] failed to save the queue', error);
    }
  }

  function wasRequestedAgain(): boolean {
    return dirty;
  }

  async function drain(): Promise<void> {
    if (running) {
      dirty = true;
      return;
    }
    running = true;
    try {
      let again = true;
      while (again) {
        dirty = false;
        await saveOnce();
        again = wasRequestedAgain();
      }
    } finally {
      running = false;
    }
  }

  function flush(): void {
    stopTimer();
    void drain();
  }

  return {
    request: () => {
      if (timer !== null) return;
      timer = setTimeout(flush, SAVE_DELAY_MS);
    },
    flush,
    dispose: () => {
      stopTimer();
      account = { lastSaved: '' };
    },
  };
}
