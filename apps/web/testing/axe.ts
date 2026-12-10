import type { AxeResults, RunOptions } from 'axe-core';

export const WCAG_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'] as const;

export interface AxeFinding {
  readonly rule: string;
  readonly help: string;
  readonly target: string;
}

export interface AxeEngine {
  run(root: Element, options: RunOptions): Promise<AxeResults>;
}

export async function axeFindings(
  engine: AxeEngine,
  root: Element,
): Promise<readonly AxeFinding[]> {
  const results = await engine.run(root, { runOnly: { type: 'tag', values: [...WCAG_TAGS] } });
  return results.violations.flatMap((violation) =>
    violation.nodes.map((node) => ({
      rule: violation.id,
      help: violation.help,
      target: node.target.join(' '),
    })),
  );
}

export function describeFindings(findings: readonly AxeFinding[]): string[] {
  return findings.map((finding) => `${finding.rule}: ${finding.help} (${finding.target})`);
}
