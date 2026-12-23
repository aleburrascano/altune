import { Notice } from '@shared/ui';

export interface RetryRefusal {
  readonly trackId: string;
  readonly text: string;
}

interface RetryRefusalsProps {
  refusals: readonly RetryRefusal[];
}

export function RetryRefusals({ refusals }: RetryRefusalsProps) {
  return refusals.map((refusal) => (
    <Notice key={refusal.trackId} kind="bad">
      {refusal.text}
    </Notice>
  ));
}
