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
  useSyncExternalStore,
} from 'react';
import { useLocation } from 'react-router-dom';

export type PanelTab = 'queue' | 'lyrics';

export type PanelCover = 'none' | 'drawer' | 'full';

export interface MediaSource {
  readonly matches: (query: string) => boolean;
  readonly subscribe: (query: string, listener: () => void) => () => void;
}

const WIDE_SCREEN = '(min-width: 1181px)';
const DRAWER_SCREEN = '(max-width: 1180px)';
const FULL_SCREEN = '(max-width: 760px)';

const browserMedia: MediaSource = {
  matches: (query) => typeof window.matchMedia === 'function' && window.matchMedia(query).matches,
  subscribe: (query, listener) => {
    if (typeof window.matchMedia !== 'function') return () => undefined;
    const list = window.matchMedia(query);
    list.addEventListener('change', listener);
    return () => {
      list.removeEventListener('change', listener);
    };
  },
};

interface PanelState {
  readonly open: boolean;
  readonly tab: PanelTab;
}

export interface PlayerPanel {
  readonly open: boolean;
  readonly tab: PanelTab;
  readonly cover: PanelCover;
  readonly optionsOpen: boolean;
  readonly toggle: (tab?: PanelTab) => void;
  readonly show: (tab: PanelTab) => void;
  readonly selectTab: (tab: PanelTab) => void;
  readonly close: () => void;
  readonly openOptions: () => void;
  readonly closeOptions: () => void;
}

const PanelContext = createContext<PlayerPanel | null>(null);

interface PlayerPanelProviderProps {
  children: ReactNode;
  media?: MediaSource | undefined;
}

function useMedia(media: MediaSource, query: string): boolean {
  const subscribe = useCallback(
    (listener: () => void) => media.subscribe(query, listener),
    [media, query],
  );
  return useSyncExternalStore(subscribe, () => media.matches(query));
}

export function PlayerPanelProvider({ children, media = browserMedia }: PlayerPanelProviderProps) {
  const drawer = useMedia(media, DRAWER_SCREEN);
  const fullScreen = useMedia(media, FULL_SCREEN);
  const [state, setState] = useState<PanelState>(() => ({
    open: media.matches(WIDE_SCREEN),
    tab: 'queue',
  }));
  const [optionsOpen, setOptionsOpen] = useState(false);
  const toggle = useCallback((tab?: PanelTab) => {
    setState((prev) => {
      if (prev.open && (tab === undefined || tab === prev.tab)) return { ...prev, open: false };
      return { open: true, tab: tab ?? prev.tab };
    });
  }, []);
  const show = useCallback((tab: PanelTab) => {
    setState({ open: true, tab });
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
    if (drawer) close();
  }, [pathname, search, drawer, close]);

  let cover: PanelCover = 'none';
  if (state.open && drawer) cover = fullScreen ? 'full' : 'drawer';

  const value = useMemo<PlayerPanel>(
    () => ({
      open: state.open,
      tab: state.tab,
      cover,
      optionsOpen,
      toggle,
      show,
      selectTab,
      close,
      openOptions,
      closeOptions,
    }),
    [state, cover, optionsOpen, toggle, show, selectTab, close, openOptions, closeOptions],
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

export function usePanelCover(): PanelCover {
  const { cover } = usePlayerPanel();
  const { current } = usePlayerSnapshot();
  return current === null ? 'none' : cover;
}
