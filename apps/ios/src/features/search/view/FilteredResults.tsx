import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Text, spacing } from '@shared/ui';

import { CorrectionBanner } from '@features/search/view/CorrectionBanner';
import { DiscoverRow } from '@features/search/view/DiscoverRow';
import { ResultsList, type ResultsCommonProps } from '@features/search/view/ResultsList';
import { kindLabel, resultKey } from '@features/search/core/resultDisplay';
import type { DiscoveryKind, DiscoveryResult } from '@shared/catalog';

interface FilteredResultsProps {
  kind: DiscoveryKind;
  results: readonly DiscoveryResult[];
  common: ResultsCommonProps;
}

export function FilteredResults({ kind, results, common }: FilteredResultsProps): ReactElement {
  const items = results.filter((r) => r.kind === kind);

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
      keyExtractor={resultKey}
      common={common}
      renderItem={({ item, index }) => (
        <DiscoverRow picked={item} position={index} onPress={common.onResultTap} />
      )}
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
