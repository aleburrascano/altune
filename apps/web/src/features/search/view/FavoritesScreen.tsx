import type { FavoriteEntry } from '@features/search/core/favorites';
import {
  type FavoriteGroup,
  favoriteGroupTitle,
  favoriteOpenPath,
  groupFavorites,
} from '@features/search/core/favorites';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import { useFavoritesList } from '@features/search/view/useFavorites';
import { strings } from '@generated/strings';
import { ActionButton, ActionLink } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { Icon } from '@shared/icons';
import { EmptyState, failureReason, Loading, RetryNotice, Thumb } from '@shared/ui';

const ICON_PX = 18;

interface FavoriteRowProps {
  entry: FavoriteEntry;
  removing: boolean;
  onRemove: (entry: FavoriteEntry) => void;
}

function FavoriteRow({ entry, removing, onRemove }: FavoriteRowProps) {
  return (
    <li className="hit">
      <Thumb
        url={entry.imageUrl}
        label={entry.title}
        size="head"
        round={entry.kind === 'artist' ? 'round' : 'square'}
      />
      <div className="hit-body">
        <ActionLink action="favorites.item.open" to={favoriteOpenPath(entry)} className="hit-title">
          {entry.title}
        </ActionLink>
        {entry.subtitle !== null && <p className="hit-line">{entry.subtitle}</p>}
      </div>
      <div className="hit-actions">
        <ActionButton
          action="favorites.item.remove"
          className="icon-btn"
          aria-label={strings.favorites.remove.label({ title: entry.title })}
          title={strings.favorites.remove.label({ title: entry.title })}
          disabled={removing}
          onAct={() => {
            onRemove(entry);
          }}
        >
          <Icon name="favoriteFilled" size={ICON_PX} />
        </ActionButton>
      </div>
    </li>
  );
}

interface GroupSectionProps {
  group: FavoriteGroup;
  isRemoving: (entry: FavoriteEntry) => boolean;
  onRemove: (entry: FavoriteEntry) => void;
}

function GroupSection({ group, isRemoving, onRemove }: GroupSectionProps) {
  const id = `favorites-${group.kind}`;
  return (
    <section aria-labelledby={id} className="section">
      <div className="section-head">
        <h2 id={id} className="section-title">
          {favoriteGroupTitle(group.kind)}
        </h2>
      </div>
      <ul className="hits">
        {group.items.map((entry) => (
          <FavoriteRow
            key={entry.key}
            entry={entry}
            removing={isRemoving(entry)}
            onRemove={onRemove}
          />
        ))}
      </ul>
    </section>
  );
}

interface FavoriteGroupsProps {
  entries: readonly FavoriteEntry[];
  isRemoving: (entry: FavoriteEntry) => boolean;
  onRemove: (entry: FavoriteEntry) => void;
}

function FavoriteGroups({ entries, isRemoving, onRemove }: FavoriteGroupsProps) {
  const groups = groupFavorites(entries);
  if (groups.length === 0) {
    return (
      <EmptyState title={strings.favorites.empty.title}>{strings.favorites.empty.body}</EmptyState>
    );
  }
  return groups.map((group) => (
    <GroupSection key={group.kind} group={group} isRemoving={isRemoving} onRemove={onRemove} />
  ));
}

export function FavoritesScreen() {
  const favorites = useFavoritesList();
  const { list } = favorites;
  return (
    <section aria-labelledby="favorites-title" className="stack">
      <header className="page-head">
        <h1 id="favorites-title">{strings.favorites.screen.title}</h1>
        {list !== undefined && list.total > 0 && (
          <p className="meta">{strings.favorites.count.label({ count: list.total })}</p>
        )}
      </header>
      {favorites.loading && <Loading label={strings.favorites.loading.status} />}
      {favorites.loadError !== null && (
        <RetryNotice
          text={strings.favorites.load.failed({
            reason: failureReason(failureKindOf(favorites.loadError)),
          })}
          action="favorites.list.retry"
          onRetry={favorites.reload}
        />
      )}
      <FailedActionNotices failed={favorites.failed} />
      {list !== undefined && (
        <FavoriteGroups
          entries={list.items}
          isRemoving={favorites.isRemoving}
          onRemove={favorites.remove}
        />
      )}
    </section>
  );
}
