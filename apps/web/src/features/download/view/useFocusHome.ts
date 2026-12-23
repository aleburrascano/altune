import type { RefObject } from 'react';
import { useLayoutEffect, useRef } from 'react';

export function useFocusHome(focusHome: () => void): RefObject<HTMLDivElement> {
  const leaving = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const element = leaving.current;
    return () => {
      if (element?.contains(document.activeElement) === true) focusHome();
    };
  }, [focusHome]);
  return leaving;
}
