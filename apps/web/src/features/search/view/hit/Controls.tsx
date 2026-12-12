import { addFavoriteLabel, removeFavoriteLabel } from '@features/search/core/favorites';
import type { Hit } from '@features/search/core/hit';
import {
  playableOf,
  saveActionable,
  saveLabel,
  saveStateOf,
  saveText,
} from '@features/search/core/owned';
import { saveActionOf } from '@features/search/view/useSaveTrack';
import type { RowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';

interface HitControlsProps {
  hit: Hit;
  actions: RowActions;
}

function FavoriteToggle({ hit, actions }: HitControlsProps) {
  const favorite = actions.isFavorite(hit);
  const busy = actions.favoriteBusy(hit);
  return (
    <ActionButton
      action="discover.favorite.toggle"
      className="button"
      aria-pressed={favorite}
      aria-label={favorite ? removeFavoriteLabel(hit.title) : addFavoriteLabel(hit.title)}
      disabled={busy || hit.favoriteKey === ''}
      onAct={() => {
        actions.toggleFavorite(hit);
      }}
    >
      {favorite ? strings.search.favorite.added.status : strings.search.favorite.add.action}
    </ActionButton>
  );
}

function SaveButton({ hit, actions }: HitControlsProps) {
  const state = saveStateOf(hit);
  const busy = actions.saveBusy(hit);
  const shown = busy ? 'saving' : state;
  return (
    <ActionButton
      action={saveActionOf(hit)}
      className="button button-primary"
      aria-label={saveLabel(shown, hit.title)}
      disabled={busy || !saveActionable(state)}
      onGuardedAct={() => {
        actions.save(hit);
      }}
    >
      {saveText(shown)}
    </ActionButton>
  );
}

function PlaylistButton({ hit, actions }: HitControlsProps) {
  return (
    <ActionButton
      action="playlists.picker.open"
      className="button"
      aria-label={strings.library.track.addToPlaylist.label({ title: hit.title })}
      onAct={() => {
        actions.addToPlaylist(hit);
      }}
    >
      {strings.library.addToPlaylist.action}
    </ActionButton>
  );
}

function PlayButton({ hit, actions }: HitControlsProps) {
  const owned = playableOf(hit) !== null;
  return (
    <ActionButton
      action="discover.result.play"
      className="button"
      aria-label={
        owned
          ? strings.library.track.play.label({ title: hit.title })
          : strings.search.hit.preview.label({ title: hit.title })
      }
      onAct={() => {
        actions.play(hit);
      }}
    >
      {owned ? strings.library.track.play.action : strings.search.hit.preview.action}
    </ActionButton>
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
