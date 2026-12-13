import { SettingRow, SettingSection, useRowIds } from '@features/settings/view/SettingRow';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import type { ReactNode } from 'react';

interface AccountSectionProps {
  email: string | undefined;
  signOut: (confirmed: () => void) => ReactNode;
}

export function AccountSection({ email, signOut }: AccountSectionProps) {
  const ids = useRowIds();
  const perform = usePerformAction();
  return (
    <SettingSection title={strings.settings.account.title}>
      <SettingRow
        label={strings.account.emailField.title}
        help={email ?? strings.settings.account.signedOut.body}
        {...ids}
      >
        {signOut(() => {
          perform('settings.sign-out.tap');
        })}
      </SettingRow>
    </SettingSection>
  );
}
