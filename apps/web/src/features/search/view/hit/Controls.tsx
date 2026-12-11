import { addFavoriteLabel, removeFavoriteLabel } from '@features/search/core/favorites';
import type { Hit } from '@features/search/core/hit';
import {
  playableOf,
  saveActionable,
  saveLabel,
  saveStateOf,
  saveText,
} from '@features/search/core/owned';
import type { RowActions } from '@features/search/view/useRowActions';

interface HitControlsProps {
  hit: Hit;
  actions: RowActions;
}

function FavoriteToggle({ hit, actions }: HitControlsProps) {
  const favorite = actions.isFavorite(hit);
  const busy = actions.favoriteBusy(hit);
  return (
    <button
      type="button"
      className="button"
      aria-pressed={favorite}
      aria-label={favorite ? removeFavoriteLabel(hit.title) : addFavoriteLabel(hit.title)}
      disabled={busy || hit.favoriteKey === ''}
      onClick={() => {
        actions.toggleFavorite(hit);
      }}
    >
      {favorite ? 'Favourited' : 'Favourite'}
    </button>
  );
}

function SaveButton({ hit, actions }: HitControlsProps) {
  const state = saveStateOf(hit);
  const busy = actions.saveBusy(hit);
  return (
    <button
      type="button"
      className="button button-primary"
      aria-label={saveLabel(busy ? 'saving' : state, hit.title)}
      disabled={busy || !saveActionable(state)}
      onClick={() => {
        actions.save(hit);
      }}
    >
      {saveText(busy ? 'saving' : state)}
    </button>
  );
}

function PlaylistButton({ hit, actions }: HitControlsProps) {
  return (
    <button
      type="button"
      className="button"
      aria-label={`Add ${hit.title} to a playlist`}
      onClick={() => {
        actions.addToPlaylist(hit);
      }}
    >
      Add to playlist
    </button>
  );
}

function PlayButton({ hit, actions }: HitControlsProps) {
  const owned = playableOf(hit) !== null;
  return (
    <button
      type="button"
      className="button"
      aria-label={owned ? `Play ${hit.title}` : `Play a preview of ${hit.title}`}
      onClick={() => {
        actions.play(hit);
      }}
    >
      {owned ? 'Play' : 'Preview'}
    </button>
  );
}

export function HitControls({ hit, actions }: HitControlsProps) {
  const canPlay = playableOf(hit) !== null || (hit.kind === 'track' && hit.previewUrl !== null);
  return (
    <div className="hit-controls">
      {canPlay && <PlayButton hit={hit} actions={actions} />}
      {hit.kind === 'track' && <SaveButton hit={hit} actions={actions} />}
      {actions.canAddToPlaylist(hit) && <PlaylistButton hit={hit} actions={actions} />}
      <FavoriteToggle hit={hit} actions={actions} />
    </div>
  );
}
