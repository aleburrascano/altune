import type { IconName } from '@generated/icons';
import { ICON_SHAPES } from '@generated/icons';
import { Icon } from '@shared/icons';
import { expectAccessible } from '@testing/axe';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const MULTI_SHAPE_ICONS: readonly IconName[] = ['account', 'addCircle', 'repeatOne'];

describe('Icon', () => {
  it('draws the play shape as an inline svg that follows the text colour', () => {
    const { container } = render(<Icon name="play" />);
    const svg = container.querySelector('svg');
    expect(svg).toHaveAttribute('stroke', 'currentColor');
    expect(svg).toHaveAttribute('viewBox', '0 0 24 24');
    expect(container.querySelectorAll('path')).toHaveLength(1);
  });

  it('is hidden from assistive technology', () => {
    const { container } = render(<Icon name="pause" />);
    expect(container.querySelector('svg')).toHaveAttribute('aria-hidden', 'true');
  });

  it('takes a size in pixels and defaults to 24', () => {
    const { container, rerender } = render(<Icon name="search" />);
    expect(container.querySelector('svg')).toHaveAttribute('width', '24');
    rerender(<Icon name="search" size={16} />);
    expect(container.querySelector('svg')).toHaveAttribute('height', '16');
  });

  it('draws an icon with every one of its shapes', () => {
    for (const name of MULTI_SHAPE_ICONS) {
      const { container, unmount } = render(<Icon name={name} />);
      expect(ICON_SHAPES[name].length).toBeGreaterThan(1);
      expect(container.querySelector('svg')?.childElementCount).toBe(ICON_SHAPES[name].length);
      unmount();
    }
  });

  it('has no accessibility violations beside a labelled button', async () => {
    const { container } = render(
      <button type="button">
        <Icon name="next" />
        Next
      </button>,
    );
    await expectAccessible(container);
  });
});
