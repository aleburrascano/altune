import { LogOut, type LucideProps } from 'lucide-react-native';
import type { ComponentType, ReactElement } from 'react';
import { View } from 'react-native';

import { useSignOut } from '@shared/auth';
import { buildSignOutAction, type SignOutAction } from '@features/account/core/signOutAction';

const SIGN_OUT_ICON_TEST_ID = 'settings-icon-log-out';

function SignOutIcon(props: LucideProps): ReactElement {
  return (
    <View testID={SIGN_OUT_ICON_TEST_ID}>
      <LogOut {...props} />
    </View>
  );
}

export interface SignOutActionWithIcon extends SignOutAction {
  icon: ComponentType<LucideProps>;
}

export function useSignOutAction(): SignOutActionWithIcon {
  const { state, signOut } = useSignOut();
  return { ...buildSignOutAction(state, signOut), icon: SignOutIcon };
}
