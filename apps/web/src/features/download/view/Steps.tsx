import type { InFlightPhase, Phase } from '@features/download/core/phase';
import { IN_FLIGHT_PHASES, isFailed, phaseRank } from '@features/download/core/phase';

const PARTLY_FILLED: Readonly<Record<InFlightPhase, string>> = {
  finding: 'f40',
  downloading: 'f50',
  finishing: 'f50',
};

function fillOf(step: InFlightPhase, phase: Phase): string {
  if (step === phase) return PARTLY_FILLED[step];
  return phaseRank(step) < phaseRank(phase) ? 'f100' : 'f0';
}

interface StepsProps {
  phase: Phase;
}

export function Steps({ phase }: StepsProps) {
  return (
    <span className={isFailed(phase) ? 'steps failed' : 'steps'} aria-hidden="true">
      {IN_FLIGHT_PHASES.map((step) => (
        <i key={step} className={fillOf(step, phase)} />
      ))}
    </span>
  );
}
