export type UpdateLogEntry = {
  readonly level: string;
  readonly code: string;
  readonly updateId?: string | undefined;
  readonly message: string;
};

export type UpdateLog = {
  readonly isEnabled: boolean;
  readonly isEmergencyLaunch: boolean;
  readonly emergencyLaunchReason?: string | null | undefined;
  readLogEntriesAsync: (maxAge?: number) => Promise<readonly UpdateLogEntry[]>;
  clearLogEntriesAsync: () => Promise<void>;
};
