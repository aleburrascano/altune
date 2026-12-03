import { TestDiscovery } from '@features/discovery/__tests__/fakes';
import React from 'react';
import { styleOf as styleOfNode } from '@testing/nodeProps';
import { fireEvent, render as renderBare, screen } from '@testing-library/react-native';

import { darkTheme } from '@shared/ui';

import { CorrectionBanner } from '@features/discovery/view/CorrectionBanner';
import { DiscoverRow } from '@features/discovery/view/DiscoverRow';
import { resultFixture } from '@features/discovery/__tests__/fixtures';
import { idlePlayback } from '@testing/queryHarness';

function render(ui: React.ReactElement): ReturnType<typeof renderBare> {
  return renderBare(ui, {
    wrapper: ({ children }) => <TestDiscovery playback={idlePlayback}>{children}</TestDiscovery>,
  });
}

function holdDown(element: Parameters<typeof fireEvent>[0]): void {
  fireEvent(element, 'responderGrant', {
    persist: () => {},
    nativeEvent: {
      touches: [],
      changedTouches: [],
      identifier: 1,
      locationX: 0,
      locationY: 0,
      pageX: 0,
      pageY: 0,
      timestamp: Date.now(),
    },
    currentTarget: { measure: () => {} },
  });
}

function styleOf(testID: string): Record<string, unknown> {
  return styleOfNode(screen.getByTestId(testID));
}

describe('discover Pressables share one press feedback', () => {
  it('dims a plain discover Pressable while it is held down', () => {
    render(
      <CorrectionBanner
        correctedQuery="radiohead"
        originalQuery="radiohed"
        onSearchOriginal={() => {}}
      />,
    );
    const link = screen.getByLabelText('Search instead for radiohed');

    holdDown(link);

    const PRESSED_OPACITY = 0.7;
    expect(styleOfNode(link).opacity).toBe(PRESSED_OPACITY);
  });

  it('leaves a plain discover Pressable at full opacity when it is not held down', () => {
    render(
      <CorrectionBanner
        correctedQuery="radiohead"
        originalQuery="radiohed"
        onSearchOriginal={() => {}}
      />,
    );

    const link = screen.getByLabelText('Search instead for radiohed');

    expect(styleOfNode(link).opacity).toBeUndefined();
  });

  it('tints a held-down result row on top of the shared dim', () => {
    render(<DiscoverRow result={resultFixture()} position={0} onPress={() => {}} />);

    holdDown(screen.getByTestId('discover-row-track-0'));

    expect(styleOf('discover-row-track-0')).toMatchObject({
      opacity: 0.7,
      backgroundColor: darkTheme.color.surface1,
    });
  });

  it('leaves a result row untinted and at full opacity when it is not held down', () => {
    render(<DiscoverRow result={resultFixture()} position={0} onPress={() => {}} />);

    const style = styleOf('discover-row-track-0');

    expect(style.opacity).toBeUndefined();
    expect(style.backgroundColor).toBeUndefined();
  });
});
