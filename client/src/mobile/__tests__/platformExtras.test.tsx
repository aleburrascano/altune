import { render } from '@testing-library/react-native';

import { makeIdlePlayback } from '@testing/factories';
import { PlaybackShortcuts, SystemNavigationBar, TabsTitle } from '@/mobile/view/platformExtras';

describe('platformExtras on native', () => {
  it('renders nothing for all three components', () => {
    const { toJSON } = render(
      <>
        <SystemNavigationBar scheme="dark" />
        <PlaybackShortcuts usePlayback={makeIdlePlayback} />
        <TabsTitle pathname="/library" />
      </>,
    );

    expect(toJSON()).toBeNull();
  });
});
