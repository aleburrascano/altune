import type { TrackId } from '@shared/catalog';
import type { MenuAnchor } from '@shared/ui';

export interface TrackRowHandlers {
  onPlay: (trackId: TrackId) => void;
  onPress: (trackId: TrackId) => void;
  onMore: (trackId: TrackId, anchor: MenuAnchor) => void;
  onRetry: (trackId: TrackId) => void;
  isRetrying: (trackId: TrackId) => boolean;
  isPlaying: (trackId: TrackId) => boolean;
}
