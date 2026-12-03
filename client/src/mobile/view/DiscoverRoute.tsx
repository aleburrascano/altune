import { useState, type ReactElement } from 'react';

import { createFocusControl, useNavigator, useScreenFocusEffect } from '@shared/navigation';
import { dismissKeyboard } from '@shared/ui';
import { DiscoverScreen } from '@features/discovery';

export function DiscoverRoute(): ReactElement {
  const navigator = useNavigator();
  const [focusControl] = useState(createFocusControl);
  useScreenFocusEffect(focusControl.enter);
  return (
    <DiscoverScreen
      navigator={navigator}
      focus={focusControl.source}
      dismissKeyboard={dismissKeyboard}
    />
  );
}
