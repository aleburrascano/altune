import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { Search } from 'lucide-react-native';

import { Button, Chip, Text, PRESSED_STYLE, spacing, useTheme, Tappable } from '@shared/ui';
import { sliceCodePoints } from '@features/search/core/searchPaging';
import { SectionLabel } from '@features/search/view/SectionLabel';
import type { SearchHistoryItem } from '@shared/catalog';

const HISTORY_LABEL_MAX_CHARS = 40;

interface RecentSearchesProps {
  historyItems: readonly SearchHistoryItem[];
  onHistoryTap: (item: SearchHistoryItem) => void;
  onClearHistory: () => void;
  clearHistoryFailed?: boolean | undefined;
  historyFailed?: boolean | undefined;
  onRetryHistory?: (() => void) | undefined;
}

type ChipsProps = Pick<RecentSearchesProps, 'historyItems' | 'onHistoryTap'>;

interface ChipProps {
  item: SearchHistoryItem;
  index: number;
  onTap: (item: SearchHistoryItem) => void;
}

function historyLabel(query: string): string {
  const label = sliceCodePoints(query, HISTORY_LABEL_MAX_CHARS);
  return label === query ? query : `${label}…`;
}

function SearchGlyph(): ReactElement {
  const theme = useTheme();
  return <Search size={32} color={theme.color.textTertiary} />;
}

function NoHistory(): ReactElement {
  return (
    <View style={styles.emptyCenter}>
      <SearchGlyph />
      <Text variant="body" tone="secondary" style={styles.emptyText}>
        Search music to get started.
      </Text>
    </View>
  );
}

interface PressState {
  pressed: boolean;
}

function clearStyle({ pressed }: PressState) {
  return pressed ? PRESSED_STYLE : null;
}
const CLEAR_A11Y = {
  accessibilityRole: 'button',
  accessibilityLabel: 'Clear search history',
  hitSlop: 8,
} as const;

interface ClearButtonProps {
  onPress: () => void;
}

function ClearButton({ onPress }: ClearButtonProps): ReactElement {
  return (
    <Tappable action="discover.history.clear" onPress={onPress} style={clearStyle} {...CLEAR_A11Y}>
      <Text variant="caption" tone="accent">
        Clear
      </Text>
    </Tappable>
  );
}

interface HistoryHeaderProps {
  onClear: () => void;
}

function HistoryHeader({ onClear }: HistoryHeaderProps): ReactElement {
  return (
    <View style={styles.header}>
      <SectionLabel>RECENT SEARCHES</SectionLabel>
      <ClearButton onPress={onClear} />
    </View>
  );
}

function ClearFailed(): ReactElement {
  return (
    <Text testID="discover-clear-history-error" variant="caption" tone="secondary">
      Couldn't clear history. Try again.
    </Text>
  );
}

function HistoryChip({ item, index, onTap }: ChipProps): ReactElement {
  return (
    <Chip
      action="discover.history.recent"
      testID={`discover-history-row-${index}`}
      label={historyLabel(item.query)}
      onPress={() => onTap(item)}
    />
  );
}

function HistoryChips(props: ChipsProps): ReactElement {
  return (
    <View style={styles.chipCloud}>
      {props.historyItems.map((item, index) => (
        <HistoryChip key={item.query_norm} item={item} index={index} onTap={props.onHistoryTap} />
      ))}
    </View>
  );
}

interface HistoryFailedProps {
  onRetry?: (() => void) | undefined;
}

function HistoryFailed({ onRetry }: HistoryFailedProps): ReactElement {
  return (
    <View testID="discover-history-error" style={styles.emptyCenter}>
      <Text variant="body" tone="secondary" style={styles.emptyText}>
        Couldn't load recent searches.
      </Text>
      <Button
        action="discover.history.retry"
        testID="discover-history-retry"
        label="Retry"
        onPress={() => onRetry?.()}
      />
    </View>
  );
}

function HistoryContent(props: RecentSearchesProps): ReactElement {
  if (props.historyItems.length === 0 && props.historyFailed === true) {
    return <HistoryFailed onRetry={props.onRetryHistory} />;
  }
  if (props.historyItems.length === 0) return <NoHistory />;
  return (
    <>
      <HistoryHeader onClear={props.onClearHistory} />
      {props.clearHistoryFailed === true ? <ClearFailed /> : null}
      <HistoryChips historyItems={props.historyItems} onHistoryTap={props.onHistoryTap} />
    </>
  );
}

export function RecentSearches(props: RecentSearchesProps): ReactElement {
  return (
    <View testID="discover-empty-no-query" style={styles.list}>
      <HistoryContent {...props} />
    </View>
  );
}

const styles = StyleSheet.create({
  list: { flex: 1, paddingTop: spacing.sm },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    marginBottom: spacing.md,
  },
  chipCloud: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
  emptyCenter: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: spacing.md },
  emptyText: { textAlign: 'center' },
});
