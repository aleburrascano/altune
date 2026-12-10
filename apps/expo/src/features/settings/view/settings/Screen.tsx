import { ChevronRight, User } from 'lucide-react-native';
import type { ReactElement } from 'react';
import { ScrollView, StyleSheet, View } from 'react-native';

import { useDevice } from '@shared/device';
import { Screen, Text, spacing, useTheme } from '@shared/ui';
import { useAppMutation } from '@shared/query';
import type { RetryOptions } from '@features/settings/core/retryOptions';
import {
  useClearHistoryPort,
  useSettingsDownloads,
} from '@features/settings/view/settings/Provider';
import { useDownloadStats, useRemoveDownloads } from '@features/settings/view/useDownloads';
import { AppearanceCard } from '@features/settings/view/AppearanceCard';
import { DangerZoneCard, type AccountDangerAction } from '@features/settings/view/DangerZoneCard';
import { LibraryCard } from '@features/settings/view/LibraryCard';
import { OfflineDownloadsCard } from '@features/settings/view/OfflineDownloadsCard';
import { SettingsCard, SettingsRow } from '@features/settings/view/settings/Card';

export interface SettingsAccount {
  email: string;
  signOut: AccountDangerAction;
}

interface SettingsScreenProps {
  retryOptions: RetryOptions;
  account: SettingsAccount;
}

export function SettingsScreen({ retryOptions, account }: SettingsScreenProps): ReactElement {
  const theme = useTheme();
  const { appVersionLabel } = useDevice();
  const { email, signOut: signOutAction } = account;
  const clearHistoryMutation = useClearHistoryPort();
  const clearHistory = useAppMutation(clearHistoryMutation(retryOptions));
  const { supported } = useSettingsDownloads();
  const stats = useDownloadStats();
  const downloads = useRemoveDownloads(stats);

  return (
    <Screen>
      <ScrollView contentContainerStyle={styles.content} showsVerticalScrollIndicator={false}>
        <Text variant="displayL" style={styles.title}>
          Settings
        </Text>

        <SettingsCard>
          <SettingsRow
            testID="settings-account"
            first
            icon={User}
            tone="accent"
            label={email || 'Not signed in'}
            detail="Account"
            right={<ChevronRight size={16} color={theme.color.textTertiary} />}
          />
        </SettingsCard>

        <AppearanceCard />

        {supported && <OfflineDownloadsCard stats={stats} />}

        <LibraryCard retryOptions={retryOptions} />

        <DangerZoneCard
          downloads={downloads}
          clearHistory={clearHistory}
          accountAction={signOutAction}
        />

        <View style={styles.footer}>
          <Text testID="settings-version" variant="caption" tone="tertiary">
            Altune {appVersionLabel()}
          </Text>
        </View>
      </ScrollView>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { paddingBottom: spacing['3xl'] },
  title: { paddingTop: spacing.sm, paddingBottom: spacing.sm },
  footer: { alignItems: 'center', paddingTop: spacing['3xl'] },
});
