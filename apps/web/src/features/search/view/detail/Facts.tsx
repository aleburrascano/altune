import type { ReactNode } from 'react';

export interface FactRow {
  readonly label: string;
  readonly value: ReactNode;
}

interface FactsProps {
  facts: readonly FactRow[];
}

export function Facts({ facts }: FactsProps) {
  if (facts.length === 0) return null;
  return (
    <dl className="facts">
      {facts.map((fact) => (
        <div key={fact.label}>
          <dt>{fact.label}</dt>
          <dd>{fact.value}</dd>
        </div>
      ))}
    </dl>
  );
}
