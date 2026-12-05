import { StyleSheet, View } from 'react-native';

import { Text, spacing, useTheme } from '@shared/ui';
const STAGING_AUTH_HOST = 'staging.altune.app';

const STAGING_BANNER_COPY =
  'Staging. Everything here is wiped every night. Use altune.duckdns.org.';

const URL_HOST = /^https?:\/\/([^/:?#]+)/i;

function isStagingBuild(authUrl: string | undefined): boolean {
  const host = URL_HOST.exec(authUrl ?? '')?.[1]?.toLowerCase();
  return host === STAGING_AUTH_HOST;
}

export interface StagingBannerProps {
  authUrl: string | undefined;
}

export function StagingBanner({ authUrl }: StagingBannerProps) {
  return isStagingBuild(authUrl) ? <StagingNotice /> : null;
}

function StagingNotice() {
  const { color } = useTheme();
  const banner = [styles.banner, { backgroundColor: color.surface2 }];
  const copy = (
    <Text tone="warning" style={styles.copy}>
      {STAGING_BANNER_COPY}
    </Text>
  );
  return <View style={banner}>{copy}</View>;
}

const styles = StyleSheet.create({
  banner: { paddingVertical: spacing.sm, paddingHorizontal: spacing.md },
  copy: { textAlign: 'center' },
});
