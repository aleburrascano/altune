import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Text, spacing } from '@shared/ui';

import { CorrectionBanner } from '@features/search/view/CorrectionBanner';
import { DiscoverRow } from '@features/search/view/discover/Row';
import { ResultsList, type ResultsCommonProps } from '@features/search/view/ResultsList';
import { kindLabel } from '@features/search/core/resultDisplay';
import type { ResultRowModel } from '@features/search/core/resultRow';
import type { DiscoveryKind } from '@shared/catalog';

interface FilteredResultsProps {
  kind: DiscoveryKind;
  items: readonly ResultRowModel[];
  common: ResultsCommonProps;
}

function rowKey(row: ResultRowModel): string {
  return row.key;
}

export function FilteredResults({ kind, items, common }: FilteredResultsProps): ReactElement {
  if (items.length === 0) {
    return (
      <View testID="discover-filtered-empty" style={styles.filteredEmpty}>
        {common.correction != null ? (
          <CorrectionBanner
            correctedQuery={common.correction.corrected}
            originalQuery={common.correction.original}
            onSearchOriginal={common.onSearchOriginal}
          />
        ) : null}
        <Text variant="body" tone="tertiary">
          No {kindLabel(kind, { plural: true }).toLowerCase()} found.
        </Text>
      </View>
    );
  }

  return (
    <ResultsList
      data={items}
      keyExtractor={rowKey}
      common={common}
      renderItem={({ item, index }) => <DiscoverRow picked={item} position={index} />}
    />
  );
}

const styles = StyleSheet.create({
  filteredEmpty: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    padding: spacing['2xl'],
  },
});
