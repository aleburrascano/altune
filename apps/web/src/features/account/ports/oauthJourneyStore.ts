export interface PendingOAuth {
  readonly correlationId: string;
  readonly startedAtWallMs: number;
}

export interface OAuthJourneyStore {
  save(pending: PendingOAuth): Promise<void>;
  take(): Promise<PendingOAuth | null>;
}
