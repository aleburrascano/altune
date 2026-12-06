import React from 'react';
import { Text } from 'react-native';
import { styleOf } from '@testing/nodeProps';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import {
  SheetHeader,
  SheetHeaderCenter,
  SheetHeaderTrailing,
  SheetScreen,
} from '@features/playback/view/SheetHeader';

const TOP_INSET = 37;
const NOTCHED_PHONE = {
  frame: { x: 0, y: 0, width: 390, height: 844 },
  insets: { top: TOP_INSET, bottom: 0, left: 0, right: 0 },
};

function renderSheet(onClose = jest.fn()) {
  render(
    <SafeAreaProvider initialMetrics={NOTCHED_PHONE}>
      <SheetScreen testID="sheet">
        <SheetHeader onClose={onClose} closeLabel="Close queue">
          <SheetHeaderCenter>
            <Text>Up Next</Text>
          </SheetHeaderCenter>
          <SheetHeaderTrailing>
            <Text>Clear</Text>
          </SheetHeaderTrailing>
        </SheetHeader>
        <Text>body</Text>
      </SheetScreen>
    </SafeAreaProvider>,
  );
  return onClose;
}

describe('SheetScreen / SheetHeader', () => {
  it('closes through the labelled chevron', () => {
    const onClose = renderSheet();
    fireEvent.press(screen.getByLabelText('Close queue'));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('renders the center, trailing and body slots', () => {
    renderSheet();
    expect(screen.getByText('Up Next')).toBeTruthy();
    expect(screen.getByText('Clear')).toBeTruthy();
    expect(screen.getByText('body')).toBeTruthy();
  });

  it('pads the container below the top safe-area inset', () => {
    renderSheet();
    const style = styleOf(screen.getByTestId('sheet'));
    expect(style.paddingTop).toBe(TOP_INSET);
    expect(style.flex).toBe(1);
  });
});
