import type { PlaylistSheetProps } from '@features/search';

export function FakePlaylistSheet({ trackIds, label, onClose }: PlaylistSheetProps) {
  return (
    <div role="dialog" aria-label="Playlist sheet">
      <p>{`${label} [${trackIds.join(',')}]`}</p>
      <button type="button" onClick={onClose}>
        Close sheet
      </button>
    </div>
  );
}
