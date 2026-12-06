import type { HistoryEntry } from '@features/search/core/hit';
import { Loading, RetryNotice } from '@features/search/view/Notices';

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
  if (loading) return <Loading label="Loading recent searches…" />;
  if (loadFailed) {
    return <RetryNotice text="Couldn't load your recent searches. Try again." onRetry={onReload} />;
  }
  return (
    <section aria-labelledby="recent-title" className="grid gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="recent-title" className="section-title">
          Recent searches
        </h2>
        {items.length > 0 && (
          <button type="button" className="button" disabled={clearing} onClick={onClear}>
            {clearing ? 'Clearing…' : 'Clear history'}
          </button>
        )}
      </div>
      {clearFailure !== null && (
        <p role="alert" className="alert">
          {clearFailure}
        </p>
      )}
      {items.length === 0 ? (
        <p className="muted">
          Nothing searched yet. Type at least two characters to find tracks, albums and artists.
        </p>
      ) : (
        <ul className="result-list">
          {items.map((item) => (
            <li key={`${item.query}-${item.executedAt}`}>
              <button
                type="button"
                className="button recent-item"
                onClick={() => {
                  onPick(item.query);
                }}
              >
                {item.query}
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
