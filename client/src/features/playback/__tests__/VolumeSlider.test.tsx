import { render, screen } from '@testing-library/react-native';

import { WIDE_LAYOUT_MIN_WIDTH } from '@shared/ui';

import { setWindowWidth } from '@testing/setWindowWidth';

import { playerContext } from '@features/playback/__tests__/fakes';
import { VolumeSlider } from '@features/playback/view/VolumeSlider';

const WithPlayer = playerContext();

describe('VolumeSlider on a wide native window', () => {
  it('renders nothing, because native volume belongs to the device', () => {
    setWindowWidth(WIDE_LAYOUT_MIN_WIDTH);

    render(
      <WithPlayer>
        <VolumeSlider />
      </WithPlayer>,
    );

    expect(screen.queryByLabelText('Volume')).toBeNull();
  });
});
