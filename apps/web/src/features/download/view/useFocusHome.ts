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

function focusThenShow(row: HTMLElement): void {
  row.focus({ preventScroll: true });
  void Promise.resolve().then(() => {
    row.scrollIntoView({ block: 'nearest' });
  });
}

function focusRowOf(leaving: HTMLElement): void {
  const row = leaving.closest('li');
  if (row !== null) focusThenShow(row);
}

export function useFocusRow<T extends HTMLElement>(): RefObject<T> {
  return useFocusHome<T>(focusRowOf);
}

export function useFocusNext<T extends HTMLElement>(focusHome: () => void): RefObject<T> {
  const focusNext = useCallback(
    (leaving: T) => {
      const next = leaving.nextElementSibling;
      if (next instanceof HTMLElement) focusThenShow(next);
      if (document.activeElement !== next) focusHome();
    },
    [focusHome],
  );
  return useFocusHome<T>(focusNext);
}
