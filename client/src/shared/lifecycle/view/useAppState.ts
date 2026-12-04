import { useEffect, useRef, useState } from 'react';

import type { AppLifecycleState } from '@shared/lifecycle/view/appState';
import { useAppStateHub } from '@shared/lifecycle/view/AppStateProvider';

export function useAppStateChange(listener: (state: AppLifecycleState) => void): void {
  const hub = useAppStateHub();
  const handlerRef = useRef(listener);

  useEffect(() => {
    handlerRef.current = listener;
  }, [listener]);

  useEffect(() => hub.subscribe((state) => handlerRef.current(state)), [hub]);
}

export function useIsForeground(): boolean {
  const hub = useAppStateHub();
  const [isForeground, setIsForeground] = useState(() => hub.isActive());

  useAppStateChange((state) => {
    setIsForeground(state === 'active');
  });

  return isForeground;
}
