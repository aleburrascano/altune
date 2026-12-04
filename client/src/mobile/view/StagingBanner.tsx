import { StyleSheet, View } from 'react-native';

import { Text, spacing, useTheme } from '@shared/ui';
const STAGING_AUTH_HOST = 'staging.altune.app';
const LEGACY_STAGING_SUPABASE_PROJECT_REF = 'ijyjoyxhwmbmriwzazbx';

const STAGING_BANNER_COPY =
  'Staging. Everything here is wiped every night. Use altune.duckdns.org.';

const URL_HOST = /^https?:\/\/([^/:?#]+)/i;

function isStagingBuild(supabaseUrl: string | undefined): boolean {
  const url = supabaseUrl ?? '';
  const host = URL_HOST.exec(url)?.[1]?.toLowerCase();
  return host === STAGING_AUTH_HOST || url.includes(LEGACY_STAGING_SUPABASE_PROJECT_REF);
}

export interface StagingBannerProps {
  supabaseUrl: string | undefined;
}

export function StagingBanner({ supabaseUrl }: StagingBannerProps) {
  return isStagingBuild(supabaseUrl) ? <StagingNotice /> : null;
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
