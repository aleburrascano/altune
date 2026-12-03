import { useEffect } from 'react';

import type { FocusEffect, FocusSource } from '@shared/navigation';

export function useOnFocus(focus: FocusSource, effect: FocusEffect): void {
  useEffect(() => focus.subscribe(effect), [focus, effect]);
}
