import { useDiscoveryPlayback } from '@features/search/view/DiscoveryProvider';
import { type TrackPlayback, type PlaybackState } from '@shared/catalog';
import { tapFeedback } from '@shared/ui';

export type PreviewPlayback =
  | { readonly hasPreview: false }
  | {
      readonly hasPreview: true;
      readonly isPlaying: boolean;
      readonly togglePreview: () => void;
    };

type Playback = TrackPlayback;

export interface PreviewSource {
  title: string;
  subtitle: string | null;
  imageUrl: string | null;
  previewUrl: string | null;
}

interface PreviewToggle {
  playback: Pick<Playback, 'play' | 'pause'>;
  isPlaying: boolean;
  feedback: typeof tapFeedback;
  item: PreviewSource;
  previewUrl: string;
}

function isPreviewPlaying(
  { track, status }: Pick<PlaybackState, 'track' | 'status'>,
  previewUrl: string,
): boolean {
  return (
    track?.source.kind === 'preview' &&
    track.source.previewUrl === previewUrl &&
    status === 'playing'
  );
}

function previewTrack(item: PreviewSource, previewUrl: string): Parameters<Playback['play']>[0] {
  return {
    source: { kind: 'preview', previewUrl },
    title: item.title,
    artist: item.subtitle ?? '',
    artworkUrl: item.imageUrl,
  };
}

function togglePreview(toggle: PreviewToggle): void {
  toggle.feedback('light');
  if (toggle.isPlaying) {
    toggle.playback.pause();
    return;
  }
  void toggle.playback.play(previewTrack(toggle.item, toggle.previewUrl));
}

function previewToggle(toggle: PreviewToggle): () => void {
  return () => togglePreview(toggle);
}

export function usePreviewPlayback(item: PreviewSource, feedback = tapFeedback): PreviewPlayback {
  const playback = useDiscoveryPlayback();
  const { track, status } = playback;
  const { previewUrl } = item;
  if (previewUrl === null) return { hasPreview: false };
  const isPlaying = isPreviewPlaying({ track, status }, previewUrl);
  const toggle = previewToggle({ isPlaying, playback, feedback, item, previewUrl });
  return { hasPreview: true, isPlaying, togglePreview: toggle };
}
