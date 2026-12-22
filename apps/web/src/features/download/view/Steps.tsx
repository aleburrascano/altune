import type { Phase } from '@features/download/core/phase';
import { isFailed } from '@features/download/core/phase';

type Fills = readonly [string, string, string];

const FILLS: Readonly<Record<Phase, Fills>> = {
  finding: ['f40', 'f0', 'f0'],
  downloading: ['f100', 'f50', 'f0'],
  finishing: ['f100', 'f100', 'f50'],
  done: ['f100', 'f100', 'f100'],
  failed: ['f100', 'f100', 'f100'],
  retrying: ['f100', 'f100', 'f100'],
};

const PARTS = ['find', 'download', 'finish'] as const;

interface StepsProps {
  phase: Phase;
}

export function Steps({ phase }: StepsProps) {
  const fills = FILLS[phase];
  return (
    <span className={isFailed(phase) ? 'steps failed' : 'steps'} aria-hidden="true">
      {PARTS.map((part, index) => (
        <i key={part} className={fills[index]} />
      ))}
    </span>
  );
}
