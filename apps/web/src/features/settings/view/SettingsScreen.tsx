import { AccountSection } from '@features/settings/view/AccountSection';
import { AppearanceSection } from '@features/settings/view/AppearanceSection';
import { DangerSection } from '@features/settings/view/DangerSection';
import { LibrarySection } from '@features/settings/view/LibrarySection';
import { ShortcutsSection } from '@features/settings/view/ShortcutsSection';
import { strings } from '@generated/strings';
import { useDevicePrefs, useDevicePrefsStore } from '@shared/devicePrefs';
import type { ReactNode } from 'react';

interface SettingsScreenProps {
  email: string | undefined;
  signOut: (confirmed: () => void) => ReactNode;
}

export function SettingsScreen({ email, signOut }: SettingsScreenProps) {
  const prefs = useDevicePrefs();
  const store = useDevicePrefsStore();
  return (
    <section aria-labelledby="settings-title" className="set">
      <h1 id="settings-title">{strings.settings.screen.title}</h1>
      <AccountSection email={email} signOut={signOut} />
      <AppearanceSection theme={prefs.theme} onChange={store.setTheme} />
      <ShortcutsSection shortcuts={prefs.shortcuts} onChange={store.setShortcuts} />
      <LibrarySection />
      <DangerSection />
    </section>
  );
}
