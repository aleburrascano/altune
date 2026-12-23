import type { Phase } from '@features/download/core/phase';
import { IN_FLIGHT_PHASES, isFailed, stepFill } from '@features/download/core/phase';

interface StepsProps {
  phase: Phase;
}

export function Steps({ phase }: StepsProps) {
  return (
    <span className={isFailed(phase) ? 'steps failed' : 'steps'} aria-hidden="true">
      {IN_FLIGHT_PHASES.map((step) => (
        <i key={step} className={`f${String(stepFill(step, phase))}`} />
      ))}
    </span>
  );
}
