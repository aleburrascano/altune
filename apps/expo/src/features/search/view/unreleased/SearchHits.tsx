import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Text, spacing } from '@shared/ui';
import { UnreleasedRow } from '@features/search/view/artist/Unreleased';
import type { UnreleasedHitModel } from '@features/search/view/unreleasedRows';

interface UnreleasedSearchHitsProps {
  hits: readonly UnreleasedHitModel[];
  limit?: number;
}

interface UnreleasedSearchHitProps {
  hit: UnreleasedHitModel;
}

function UnreleasedSearchHitCard({ hit }: UnreleasedSearchHitProps): ReactElement {
  return (
    <View testID={`discover-unreleased-hit-${hit.key}`} style={styles.hit}>
      <UnreleasedRow row={hit.row} />
      <Text variant="label" tone="secondary" numberOfLines={1}>
        {hit.artistName}
      </Text>
    </View>
  );
}

export function UnreleasedSearchHits({ hits, limit }: UnreleasedSearchHitsProps): ReactElement {
  return (
    <View style={styles.grid}>
      {hits.slice(0, limit).map((hit) => (
        <UnreleasedSearchHitCard key={hit.hitKey} hit={hit} />
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.md },
  hit: { gap: spacing.xs },
});
