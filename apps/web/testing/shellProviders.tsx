import type { ReactNode } from 'react';
import {
  DevicePrefsProvider,
  createDevicePrefs,
  createLocalPrefsStorage,
} from '@shared/devicePrefs';
import { DownloadsProvider } from '@features/download';
import { SettingsProvider } from '@features/settings';
import type { SettingsPorts } from '@features/settings';
import { fakeDownloadsService } from '@testing/downloadFakes';
import { MapStorage } from '@testing/mapStorage';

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
        Promise.resolve({ scanned: 0, updated: 0, truncated: false, nextOffset: 0 }),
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
