import type { HistoryEntry } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Loading, RetryNotice } from '@shared/ui';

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
    <section aria-labelledby="recent-title" className="grid gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="recent-title" className="section-title">
          {strings.search.recent.title}
        </h2>
        {items.length > 0 && (
          <ActionButton
            action="discover.recent.clear"
            className="button"
            disabled={clearing}
            onAct={onClear}
          >
            {clearing ? strings.search.recent.clearing.status : strings.search.recent.clear.action}
          </ActionButton>
        )}
      </div>
      {clearFailure !== null && (
        <p role="alert" className="alert">
          {clearFailure}
        </p>
      )}
      {items.length === 0 ? (
        <p className="muted">{strings.search.recent.empty}</p>
      ) : (
        <ul className="result-list">
          {items.map((item) => (
            <li key={`${item.query}-${item.executedAt}`}>
              <ActionButton
                action="discover.recent.pick"
                className="button recent-item"
                onAct={() => {
                  onPick(item.query);
                }}
              >
                {item.query}
              </ActionButton>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
