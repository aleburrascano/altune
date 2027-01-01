import { axeFindings, expectAccessible } from '@testing/axe';
import axe from 'axe-core';
import { describe, expect, it } from 'vitest';

async function rulesFound(html: string): Promise<readonly string[]> {
  const host = document.createElement('div');
  host.innerHTML = html;
  document.body.append(host);
  const findings = await axeFindings(host);
  host.remove();
  return findings.map((finding) => finding.rule);
}

describe('the a11y check (axe, WCAG 2.2 AA tags) catches a planted violation', () => {
  it('a11y: reports an image with no alt text', async () => {
    expect(await rulesFound('<img src="cover.png">')).toContain('image-alt');
  });

  it('a11y: reports a button with no accessible name', async () => {
    expect(await rulesFound('<button type="button"></button>')).toContain('button-name');
  });

  it('a11y: reports an input with no label', async () => {
    expect(await rulesFound('<input type="text">')).toContain('label');
  });

  it('a11y: reports nothing for a named, labelled fragment', async () => {
    const good =
      '<main><h1>Title</h1><img src="cover.png" alt="Cover"><button type="button">Play</button></main>';
    expect(await rulesFound(good)).toEqual([]);
  });

  it('a11y: expectAccessible fails on a planted violation and passes once it is fixed', async () => {
    const host = document.createElement('div');
    host.innerHTML = '<img src="cover.png">';
    document.body.append(host);
    try {
      await expect(expectAccessible(host)).rejects.toThrow('image-alt');
      host.innerHTML = '<img src="cover.png" alt="Cover">';
      await expectAccessible(host);
    } finally {
      host.remove();
    }
  });

  it('a11y: expectAccessible leaves no theme set on the page', async () => {
    await expectAccessible();
    expect(document.documentElement.dataset.theme).toBeUndefined();
  });

  it('a11y: expectAccessible scans the page once, since no theme stylesheet reaches the test page', async () => {
    let scans = 0;
    axe.configure({
      checks: [
        {
          id: 'count-scans',
          evaluate: () => {
            scans += 1;
            return true;
          },
        },
      ],
      rules: [{ id: 'count-scans', selector: 'body', tags: ['wcag2a'], any: ['count-scans'] }],
    });
    try {
      await expectAccessible();
      expect(scans).toBe(1);
    } finally {
      axe.reset();
    }
  });
});
