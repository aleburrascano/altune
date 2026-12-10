import { useEffect, type ReactElement } from 'react';
import { ActivityIndicator, StyleSheet, View } from 'react-native';

import { Banner, Text, spacing } from '@shared/ui';

import { useDetailAcquisition } from '@features/search/view/detail/Provider';
import type { LateralNavHandle } from '@features/search/view/detail/useNavigation';
import { saveFailureBanner, type SaveFailure } from '@features/search/core/saveTrack';

const styles = StyleSheet.create({
  banner: { marginTop: spacing.lg },
  lateralLoading: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.sm,
    marginTop: spacing.md,
  },
});

function SearchingIndicator(): ReactElement {
  return (
    <View style={styles.lateralLoading}>
      <ActivityIndicator size="small" />
      <Text variant="label" tone="secondary">
        Searching...
      </Text>
    </View>
  );
}

const dangerBannerProps = { tone: 'danger' as const, style: styles.banner };

interface SaveFailureBannerProps {
  saveFailure: SaveFailure;
}

function SaveFailureBanner({ saveFailure }: SaveFailureBannerProps): ReactElement {
  const { trackId, copy } = saveFailure;
  const message = copy.body;
  const { recordFailureShownOnce } = useDetailAcquisition();
  useEffect(() => {
    if (trackId !== undefined) recordFailureShownOnce(trackId, message);
  }, [recordFailureShownOnce, trackId, message]);
  return (
    <Banner testID="detail-save-error" surface="search.detail.save" {...dangerBannerProps}>
      {saveFailureBanner(saveFailure)}
    </Banner>
  );
}

interface LateralErrorBannerProps {
  error: string;
}

function LateralErrorBanner({ error }: LateralErrorBannerProps): ReactElement {
  return (
    <Banner
      testID="detail-lateral-error"
      surface="search.detail.lateral_nav"
      {...dangerBannerProps}
    >
      {error}
    </Banner>
  );
}

interface TrackStatusBannersProps {
  saveFailure: SaveFailure | null;
  lateralNav: LateralNavHandle;
}

export function TrackStatusBanners(props: TrackStatusBannersProps): ReactElement {
  const { saveFailure, lateralNav } = props;
  return (
    <>
      {saveFailure !== null ? <SaveFailureBanner saveFailure={saveFailure} /> : null}
      {lateralNav.error !== null ? <LateralErrorBanner error={lateralNav.error} /> : null}
      {lateralNav.state === 'searching' ? <SearchingIndicator /> : null}
    </>
  );
}
