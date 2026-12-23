import type { RefObject } from 'react';
import { useCallback, useLayoutEffect, useRef } from 'react';

export function useFocusHome<T extends HTMLElement>(focusHome: (leaving: T) => void): RefObject<T> {
  const leaving = useRef<T>(null);
  useLayoutEffect(() => {
    const element = leaving.current;
    return () => {
      if (element?.contains(document.activeElement) === true) focusHome(element);
    };
  }, [focusHome]);
  return leaving;
}

function focusRowOf(leaving: HTMLElement): void {
  leaving.closest('li')?.focus();
}

export function useFocusRow<T extends HTMLElement>(): RefObject<T> {
  return useFocusHome<T>(focusRowOf);
}

export function useFocusNext<T extends HTMLElement>(focusHome: () => void): RefObject<T> {
  const focusNext = useCallback(
    (leaving: T) => {
      const next = leaving.nextElementSibling;
      if (next instanceof HTMLElement) next.focus();
      else focusHome();
    },
    [focusHome],
  );
  return useFocusHome<T>(focusNext);
}
