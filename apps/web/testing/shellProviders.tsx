import { DownloadsProvider } from '@features/download';
import type { SettingsPorts } from '@features/settings';
import { SettingsProvider } from '@features/settings';
import {
  createDevicePrefs,
  createLocalPrefsStorage,
  DevicePrefsProvider,
} from '@shared/devicePrefs';
import { fakeDownloadsService } from '@testing/downloadFakes';
import { MapStorage } from '@testing/mapStorage';
import type { ReactNode } from 'react';

function devicePrefs() {
  return createDevicePrefs({
    storage: createLocalPrefsStorage(() => new MapStorage()),
    theme: { show: () => undefined },
  });
}

function settingsPorts(): SettingsPorts {
  return {
    settings: {
      backfillFeatured: () =>
        Promise.resolve({ scanned: 0, updated: 0, failed: 0, truncated: false, nextOffset: 0 }),
      clearSearchHistory: () => Promise.resolve(),
    },
    libraryChanged: () => undefined,
    historyCleared: () => undefined,
  };
}

interface ShellProvidersProps {
  children: ReactNode;
}

export function ShellProviders({ children }: ShellProvidersProps) {
  return (
    <DevicePrefsProvider store={devicePrefs()}>
      <DownloadsProvider service={fakeDownloadsService()}>
        <SettingsProvider ports={settingsPorts()}>{children}</SettingsProvider>
      </DownloadsProvider>
    </DevicePrefsProvider>
  );
}
