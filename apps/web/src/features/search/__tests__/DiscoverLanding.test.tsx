import { portsWith, renderSearch, scriptedSearch } from '@features/search/__tests__/searchHarness';
import { expectAccessible } from '@testing/axe';
import { pageOf } from '@testing/searchFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

function renderStart() {
  renderSearch(portsWith({ search: scriptedSearch([pageOf({ results: [] })]).search }), '/');
}

describe('the search start page intro', () => {
  it('says what Search does and lists the three steps', () => {
    renderStart();

    expect(
      screen.getByText(
        'Search across music sources, save what you find to a library you own, then stream it from there.',
      ),
    ).toBeVisible();
    const steps = screen.getByRole('list', { name: 'How it works' });
    expect(
      within(steps)
        .getAllByRole('listitem')
        .map((item) => item.textContent),
    ).toEqual(['Search every source', 'Save to your library', 'Stream it from there']);
  });

  it('a11y: the start page with its intro has no axe violations', async () => {
    renderStart();

    await expectAccessible();
  });
});
