import { strings } from '@generated/strings';
import type { components } from '@generated/wire.generated';

export type InFlightPhase = 'finding' | 'downloading' | 'finishing';

export type Phase = InFlightPhase | 'done' | 'failed' | 'retrying';

type Stage = components['schemas']['AcquisitionStage'];

const STAGE_PHASE: Readonly<Record<Stage, InFlightPhase>> = {
  search: 'finding',
  select: 'finding',
  download: 'downloading',
  tag: 'finishing',
  store: 'finishing',
  update_track: 'finishing',
};

const PHASE_RANK: Readonly<Record<Phase, number>> = {
  finding: 0,
  downloading: 1,
  finishing: 2,
  done: 3,
  failed: 3,
  retrying: 3,
};

const PHASE_LABEL: Readonly<Record<Phase, string>> = {
  finding: strings.download.phase.finding.status,
  downloading: strings.download.phase.downloading.status,
  finishing: strings.download.phase.finishing.status,
  done: strings.download.phase.done.status,
  failed: strings.download.phase.failed.status,
  retrying: strings.download.phase.failed.status,
};

export const IN_FLIGHT_PHASES: readonly InFlightPhase[] = ['finding', 'downloading', 'finishing'];

export function phaseOfStage(stage: unknown): InFlightPhase | null {
  const known = Object.entries(STAGE_PHASE).find(([name]) => name === stage);
  return known?.[1] ?? null;
}

export function phaseRank(phase: Phase): number {
  return PHASE_RANK[phase];
}

type StepFill = 0 | 40 | 50 | typeof FULL;

const FULL = 100;
const PARTLY_FILLED: Readonly<Record<InFlightPhase, StepFill>> = {
  finding: 40,
  downloading: 50,
  finishing: 50,
};

export function stepFill(step: InFlightPhase, phase: Phase): StepFill {
  if (step === phase) return PARTLY_FILLED[step];
  return phaseRank(step) < phaseRank(phase) ? FULL : 0;
}

export function phaseLabel(phase: Phase): string {
  return PHASE_LABEL[phase];
}

export function isFailed(phase: Phase | 'completed' | undefined): boolean {
  return phase === 'failed' || phase === 'retrying';
}

export function isRunning(phase: Phase | 'completed'): boolean {
  return IN_FLIGHT_PHASES.some((running) => running === phase);
}

export function isSettled(phase: Phase | 'completed'): boolean {
  return phase === 'done' || phase === 'failed' || phase === 'retrying';
}
