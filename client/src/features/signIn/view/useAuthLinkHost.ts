import { useDevice } from '@shared/device';
import { appLinkHost, type AuthLinkHost } from '@features/signIn/core/authRedirect';

export function useAuthLinkHost(): AuthLinkHost {
  return appLinkHost(useDevice());
}
