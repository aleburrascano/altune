import type { RefObject } from 'react';
import { useLayoutEffect, useRef } from 'react';

export function useFocusHome<T extends HTMLElement>(focusHome: () => void): RefObject<T> {
  const leaving = useRef<T>(null);
  useLayoutEffect(() => {
    const element = leaving.current;
    return () => {
      if (element?.contains(document.activeElement) === true) focusHome();
    };
  }, [focusHome]);
  return leaving;
}
