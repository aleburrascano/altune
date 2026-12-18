import { addFavoriteLabel, removeFavoriteLabel } from '@features/search/core/favorites';
import type { Hit } from '@features/search/core/hit';
import { playableOf, saveActionable, saveStateOf } from '@features/search/core/owned';
import { SaveAction } from '@features/search/view/hit/SaveAction';
import type { RowActions } from '@features/search/view/useRowActions';
import { saveActionOf } from '@features/search/view/useSaveTrack';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';

const ICON_PX = 18;

type ControlsSize = 'row' | 'hero';

interface HitControlsProps {
  hit: Hit;
  actions: RowActions;
  size?: ControlsSize;
}

type FavoriteState = 'working' | 'favourite' | 'not-favourite';

function favoriteText(state: FavoriteState): string {
  switch (state) {
    case 'working':
      return strings.search.favorite.working.status;
    case 'favourite':
      return strings.search.favorite.added.status;
    case 'not-favourite':
      return strings.search.favorite.add.action;
  }
}

function favoriteStateOf(hit: Hit, actions: RowActions): FavoriteState {
  if (actions.favoriteBusy(hit)) return 'working';
  return actions.isFavorite(hit) ? 'favourite' : 'not-favourite';
}

export function FavoriteToggle({ hit, actions, size }: Required<HitControlsProps>) {
  const favorite = actions.isFavorite(hit);
  const busy = actions.favoriteBusy(hit);
  const disabled = busy || hit.favoriteKey === '';
  const text = favoriteText(favoriteStateOf(hit, actions));
  const icon = <Icon name={favorite ? 'favoriteFilled' : 'favorite'} size={ICON_PX} />;
  if (size === 'hero') {
    return (
      <ActionButton
        action="discover.favorite.toggle"
        className="btn"
        aria-pressed={favorite}
        aria-busy={busy}
        disabled={disabled}
        onAct={() => {
          actions.toggleFavorite(hit);
        }}
      >
        {icon}
        {text}
      </ActionButton>
    );
  }
  return (
    <ActionButton
      action="discover.favorite.toggle"
      className="icon-btn"
      aria-pressed={favorite}
      aria-label={favorite ? removeFavoriteLabel(hit.title) : addFavoriteLabel(hit.title)}
      title={text}
      aria-busy={busy}
      disabled={disabled}
      onAct={() => {
        actions.toggleFavorite(hit);
      }}
    >
      {icon}
    </ActionButton>
  );
}

function PlaylistButton({ hit, actions, size }: Required<HitControlsProps>) {
  const text = strings.library.addToPlaylist.action;
  if (size === 'hero') {
    return (
      <ActionButton
        action="playlists.picker.open"
        className="btn"
        onAct={() => {
          actions.addToPlaylist(hit);
        }}
      >
        <Icon name="playlist" size={ICON_PX} />
        {text}
      </ActionButton>
    );
  }
  return (
    <ActionButton
      action="playlists.picker.open"
      className="icon-btn"
      aria-label={strings.library.track.addToPlaylist.label({ title: hit.title })}
      title={text}
      onAct={() => {
        actions.addToPlaylist(hit);
      }}
    >
      <Icon name="addCircle" size={ICON_PX} />
    </ActionButton>
  );
}

interface PlayButtonProps extends Required<HitControlsProps> {
  primary: boolean;
}

function PlayButton({ hit, actions, size, primary }: PlayButtonProps) {
  const owned = playableOf(hit) !== null;
  const text = owned ? strings.library.track.play.action : strings.search.hit.preview.action;
  const icon = <Icon name="play" size={ICON_PX} />;
  if (size === 'hero') {
    return (
      <ActionButton
        action="discover.result.play"
        className={primary ? 'btn btn-primary' : 'btn'}
        onAct={() => {
          actions.play(hit);
        }}
      >
        {icon}
        {text}
      </ActionButton>
    );
  }
  return (
    <ActionButton
      action="discover.result.play"
      className="icon-btn"
      aria-label={
        owned
          ? strings.library.track.play.label({ title: hit.title })
          : strings.search.hit.preview.label({ title: hit.title })
      }
      title={text}
      onAct={() => {
        actions.play(hit);
      }}
    >
      {icon}
    </ActionButton>
  );
}

export function HitControls({ hit, actions, size = 'row' }: HitControlsProps) {
  const owned = playableOf(hit) !== null;
  const canPlay = owned || (hit.kind === 'track' && hit.previewUrl !== null);
  const state = saveStateOf(hit);
  const shared = { hit, actions, size };
  return (
    <>
      {canPlay && <PlayButton {...shared} primary={owned} />}
      {hit.kind === 'track' && (
        <SaveAction
          title={hit.title}
          state={state}
          busy={actions.saveBusy(hit)}
          action={saveActionOf(hit)}
          large={size === 'hero'}
          primary={size === 'hero' && !owned && saveActionable(state)}
          onSave={() => {
            actions.save(hit);
          }}
        />
      )}
      {actions.canAddToPlaylist(hit) && <PlaylistButton {...shared} />}
      <FavoriteToggle {...shared} />
    </>
  );
}
