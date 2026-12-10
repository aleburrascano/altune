import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react-native';
import { styleOf } from '@testing/nodeProps';

import { CollapsibleSectionHeader } from '@features/search/view/CollapsibleSectionHeader';

const TWO_PRESSES = 2;
const MIN_TAP_TARGET = 48;

describe('CollapsibleSectionHeader with a toggle', () => {
  it('shows its label and calls onToggle once per press', () => {
    const onToggle = jest.fn();
    render(
      <CollapsibleSectionHeader
        label="More from this album"
        expanded={false}
        onToggle={onToggle}
        testID="probe-header"
        accessibilityLabel="Show more tracks"
      />,
    );

    expect(screen.getByText('More from this album')).toBeTruthy();
    fireEvent.press(screen.getByTestId('probe-header'));
    fireEvent.press(screen.getByTestId('probe-header'));

    expect(onToggle).toHaveBeenCalledTimes(TWO_PRESSES);
  });

  it('carries the caller accessibility label on a button', () => {
    render(
      <CollapsibleSectionHeader
        label="Explore"
        expanded
        onToggle={() => {}}
        testID="probe-header"
        accessibilityLabel="Collapse discography"
      />,
    );

    const header = screen.getByTestId('probe-header');
    expect(header.props.accessibilityLabel).toBe('Collapse discography');
    expect(header.props.accessibilityRole).toBe('button');
    expect(screen.getByRole('button', { name: 'Collapse discography' })).toBeTruthy();
  });

  it('keeps an interactive header at least 48pt tall', () => {
    render(
      <CollapsibleSectionHeader
        label="Explore"
        expanded={false}
        onToggle={() => {}}
        testID="probe-header"
        accessibilityLabel="Explore full discography"
      />,
    );

    const style = styleOf(screen.getByTestId('probe-header'));
    expect(style.minHeight).toBeGreaterThanOrEqual(MIN_TAP_TARGET);
  });
});

describe('CollapsibleSectionHeader without a toggle', () => {
  it('renders its label as a static header that offers no button', () => {
    render(<CollapsibleSectionHeader label="More from this album" expanded />);

    expect(screen.getByText('More from this album')).toBeTruthy();
    expect(screen.queryByRole('button')).toBeNull();
  });
});
