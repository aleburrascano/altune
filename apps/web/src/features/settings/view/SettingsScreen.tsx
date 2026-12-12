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
    <section aria-labelledby="settings-title" className="grid gap-6">
      <h1 id="settings-title">{strings.settings.screen.title}</h1>
      <div>
        <h2 className="section-title">{strings.settings.account.title}</h2>
        <p className="muted">{email ?? strings.settings.account.signedOut.body}</p>
      </div>
      <AppearanceSection theme={prefs.theme} onChange={store.setTheme} />
      <ShortcutsSection shortcuts={prefs.shortcuts} onChange={store.setShortcuts} />
      <LibrarySection />
      <DangerSection signOut={signOut} />
    </section>
  );
}
