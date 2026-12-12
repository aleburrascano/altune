export type RefreshTrigger = 'timer' | 'resume';

export interface RestoreSteps {
  readonly readStoredMs: number;
  readonly refreshRequestMs?: number | undefined;
  readonly persistMs?: number | undefined;
}

export interface RefreshSteps {
  readonly requestMs: number;
  readonly persistMs: number;
}

export interface RefreshWatch {
  succeeded(steps: RefreshSteps): void;
  failed(transient: boolean, sessionKept: boolean): void;
}

export interface SessionObserver {
  readonly nowMs: () => number;
  restored(signedIn: boolean, steps: RestoreSteps): void;
  refreshing(trigger: RefreshTrigger): RefreshWatch;
}

const IDLE_WATCH: RefreshWatch = {
  succeeded: () => undefined,
  failed: () => undefined,
};

export const NO_OBSERVER: SessionObserver = {
  nowMs: () => 0,
  restored: () => undefined,
  refreshing: () => IDLE_WATCH,
};
