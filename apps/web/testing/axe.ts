import axe from 'axe-core';

export const WCAG_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'] as const;
const THEMES = ['light', 'dark'] as const;

export interface AxeFinding {
  readonly rule: string;
  readonly help: string;
  readonly target: string;
}

export async function axeFindings(root: Element): Promise<readonly AxeFinding[]> {
  const results = await axe.run(root, { runOnly: { type: 'tag', values: [...WCAG_TAGS] } });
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

export async function expectAccessible(root: Element = document.body): Promise<void> {
  const html = document.documentElement;
  try {
    for (const theme of THEMES) {
      html.dataset['theme'] = theme;
      const found = describeFindings(await axeFindings(root));
      if (found.length > 0) {
        throw new Error(`axe findings in the ${theme} theme:\n${found.join('\n')}`);
      }
    }
  } finally {
    delete html.dataset['theme'];
  }
}
