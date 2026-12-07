export interface PkcePair {
  readonly verifier: string;
  readonly challenge: string;
}

export type CreatePkcePair = () => Promise<PkcePair>;
