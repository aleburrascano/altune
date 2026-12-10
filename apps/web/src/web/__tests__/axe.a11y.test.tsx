import axe from 'axe-core';
import { describe, expect, it } from 'vitest';
import { axeFindings } from '@testing/axe';

async function rulesFound(html: string): Promise<readonly string[]> {
  const host = document.createElement('div');
  host.innerHTML = html;
  document.body.append(host);
  const findings = await axeFindings(axe, host);
  host.remove();
  return findings.map((finding) => finding.rule);
}

describe('the axe check catches a planted violation', () => {
  it('reports an image with no alt text', async () => {
    expect(await rulesFound('<img src="cover.png">')).toContain('image-alt');
  });

  it('reports a button with no accessible name', async () => {
    expect(await rulesFound('<button type="button"></button>')).toContain('button-name');
  });

  it('reports an input with no label', async () => {
    expect(await rulesFound('<input type="text">')).toContain('label');
  });

  it('reports nothing for a named, labelled fragment', async () => {
    const good =
      '<main><h1>Title</h1><img src="cover.png" alt="Cover"><button type="button">Play</button></main>';
    expect(await rulesFound(good)).toEqual([]);
  });
});
