import { AppearanceSection } from '@features/settings/view/AppearanceSection';
import { DangerSection } from '@features/settings/view/DangerSection';
import { LibrarySection } from '@features/settings/view/LibrarySection';
import { ShortcutsSection } from '@features/settings/view/ShortcutsSection';
import { useDevicePrefs, useDevicePrefsStore } from '@shared/devicePrefs';
import type { ReactNode } from 'react';

interface SettingsScreenProps {
  email: string | undefined;
  signOut: ReactNode;
}

export function SettingsScreen({ email, signOut }: SettingsScreenProps) {
  const prefs = useDevicePrefs();
  const store = useDevicePrefsStore();
  return (
    <section aria-labelledby="settings-title" className="grid gap-6">
      <h1 id="settings-title">Settings</h1>
      <div>
        <h2 className="section-title">Account</h2>
        <p className="muted">{email ?? 'Not signed in'}</p>
      </div>
      <AppearanceSection theme={prefs.theme} onChange={store.setTheme} />
      <ShortcutsSection shortcuts={prefs.shortcuts} onChange={store.setShortcuts} />
      <LibrarySection />
      <DangerSection signOut={signOut} />
    </section>
  );
}
