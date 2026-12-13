import { Thumb } from '@shared/ui';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

function thumbOf(container: HTMLElement): HTMLElement {
  const thumb = container.querySelector<HTMLElement>('.thumb');
  if (thumb === null) throw new Error('no thumb');
  return thumb;
}

describe('Thumb', () => {
  it('draws the image when it has one, even with a label', () => {
    const { container } = render(
      <Thumb url="https://img.example/a.jpg" round="square" size="cover" label="Dawn" />,
    );

    expect(container.querySelector('img')).toHaveAttribute('src', 'https://img.example/a.jpg');
    expect(container.querySelector('.sleeve')).toBeNull();
  });

  it('sets the label as a sleeve when it is big and has no image', () => {
    const { container } = render(<Thumb url={null} round="square" size="fill" label="Dawn" />);

    expect(container.querySelector('.sleeve')).toHaveTextContent('Dawn');
    expect(thumbOf(container)).toHaveClass('thumb-fill', 'fill');
  });

  it('sets initials as the sleeve of a round thumb', () => {
    const { container } = render(
      <Thumb url={null} round="round" size="head" label="Massive Attack" />,
    );

    expect(container.querySelector('.sleeve')).toHaveTextContent('MA');
    expect(thumbOf(container)).toHaveClass('round');
  });

  it('keeps the icon in a small thumb and where there is no label', () => {
    const small = render(<Thumb url={null} round="square" size="list" label="Dawn" />);
    expect(small.container.querySelector('.sleeve')).toBeNull();
    expect(small.container.querySelector('svg')).not.toBeNull();

    const plain = render(<Thumb url={null} round="round" />);
    expect(plain.container.querySelector('svg')).not.toBeNull();
  });

  it('gets the hero gradient with no image when asked, and none with an image', () => {
    const bare = render(<Thumb url={null} round="square" size="cover" label="Dawn" hero />);
    expect(thumbOf(bare.container)).toHaveClass('thumb-hero');

    const covered = render(
      <Thumb url="https://img.example/a.jpg" round="square" size="cover" hero />,
    );
    expect(thumbOf(covered.container)).not.toHaveClass('thumb-hero');
  });

  it('is hidden from assistive technology', () => {
    const { container } = render(<Thumb url={null} round="square" />);

    expect(thumbOf(container)).toHaveAttribute('aria-hidden', 'true');
  });
});
