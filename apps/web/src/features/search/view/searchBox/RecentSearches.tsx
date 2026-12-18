import type { HistoryEntry } from '@features/search/core/searchQuery';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { Loading, RetryNotice } from '@shared/ui';

const ICON_PX = 20;

interface RecentSearchesProps {
  items: readonly HistoryEntry[];
  loading: boolean;
  loadFailed: boolean;
  clearing: boolean;
  clearFailure: string | null;
  onPick: (query: string) => void;
  onClear: () => void;
  onReload: () => void;
}

export function RecentSearches({
  items,
  loading,
  loadFailed,
  clearing,
  clearFailure,
  onPick,
  onClear,
  onReload,
}: RecentSearchesProps) {
  if (loading) return <Loading label={strings.search.recent.loading.status} />;
  if (loadFailed) {
    return (
      <RetryNotice
        text={strings.search.recent.failed}
        action="discover.recent.retry"
        onRetry={onReload}
      />
    );
  }
  return (
    <section aria-labelledby="recent-title" className="section">
      <div className="section-head">
        <h2 id="recent-title" className="section-title">
          {strings.search.recent.title}
        </h2>
        {items.length > 0 && (
          <ActionButton
            action="discover.recent.clear"
            className="btn btn-quiet btn-sm"
            disabled={clearing}
            onAct={onClear}
          >
            {clearing ? strings.search.recent.clearing.status : strings.search.recent.clear.action}
          </ActionButton>
        )}
      </div>
      {clearFailure !== null && (
        <p role="alert" className="notice alert">
          {clearFailure}
        </p>
      )}
      {items.length === 0 ? (
        <div className="empty">
          <p>{strings.search.recent.empty}</p>
        </div>
      ) : (
        <ul className="sx-recent">
          {items.map((item) => (
            <li key={`${item.query}-${item.executedAt}`}>
              <ActionButton
                action="discover.recent.pick"
                onAct={() => {
                  onPick(item.query);
                }}
              >
                <Icon name="recent" size={ICON_PX} />
                <span className="sx-recent-text">{item.query}</span>
              </ActionButton>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
