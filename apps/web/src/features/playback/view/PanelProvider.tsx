import { usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import type { ReactNode } from 'react';
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { useLocation } from 'react-router-dom';

export type PanelTab = 'queue' | 'lyrics';

const WIDE_SCREEN = '(min-width: 1181px)';
const DRAWER_SCREEN = '(max-width: 1180px)';

interface PanelState {
  readonly open: boolean;
  readonly tab: PanelTab;
}

export interface PlayerPanel {
  readonly open: boolean;
  readonly tab: PanelTab;
  readonly optionsOpen: boolean;
  readonly toggle: (tab?: PanelTab) => void;
  readonly selectTab: (tab: PanelTab) => void;
  readonly close: () => void;
  readonly openOptions: () => void;
  readonly closeOptions: () => void;
}

const PanelContext = createContext<PlayerPanel | null>(null);

function matches(query: string): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia(query).matches;
}

interface PlayerPanelProviderProps {
  children: ReactNode;
}

export function PlayerPanelProvider({ children }: PlayerPanelProviderProps) {
  const [state, setState] = useState<PanelState>(() => ({
    open: matches(WIDE_SCREEN),
    tab: 'queue',
  }));
  const [optionsOpen, setOptionsOpen] = useState(false);
  const toggle = useCallback((tab?: PanelTab) => {
    setState((prev) => {
      if (prev.open && (tab === undefined || tab === prev.tab)) return { ...prev, open: false };
      return { open: true, tab: tab ?? prev.tab };
    });
  }, []);
  const selectTab = useCallback((tab: PanelTab) => {
    setState((prev) => ({ ...prev, tab }));
  }, []);
  const close = useCallback(() => {
    setState((prev) => ({ ...prev, open: false }));
  }, []);
  const openOptions = useCallback(() => {
    setOptionsOpen(true);
  }, []);
  const closeOptions = useCallback(() => {
    setOptionsOpen(false);
  }, []);

  const { pathname, search } = useLocation();
  const seen = useRef(`${pathname}${search}`);
  useEffect(() => {
    const here = `${pathname}${search}`;
    if (seen.current === here) return;
    seen.current = here;
    if (matches(DRAWER_SCREEN)) close();
  }, [pathname, search, close]);

  const value = useMemo<PlayerPanel>(
    () => ({
      open: state.open,
      tab: state.tab,
      optionsOpen,
      toggle,
      selectTab,
      close,
      openOptions,
      closeOptions,
    }),
    [state, optionsOpen, toggle, selectTab, close, openOptions, closeOptions],
  );
  return <PanelContext.Provider value={value}>{children}</PanelContext.Provider>;
}

export function usePlayerPanel(): PlayerPanel {
  const panel = useContext(PanelContext);
  if (panel === null) throw new Error('usePlayerPanel needs a PlayerPanelProvider above it');
  return panel;
}

export function usePlayerPanelOpen(): boolean {
  const { open } = usePlayerPanel();
  const { current } = usePlayerSnapshot();
  return open && current !== null;
}
