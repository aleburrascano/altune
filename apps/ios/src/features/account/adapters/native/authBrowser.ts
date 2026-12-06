import * as WebBrowser from 'expo-web-browser';

import { warn } from '@shared/log';

import type { AuthBrowser } from '@features/account/ports/ports';

WebBrowser.maybeCompleteAuthSession();

export const nativeAuthBrowser: AuthBrowser = {
  openAuthSession: (url, redirectUrl) => WebBrowser.openAuthSessionAsync(url, redirectUrl),
  dismissAuthSession: () => {
    try {
      WebBrowser.dismissAuthSession();
    } catch (error) {
      warn('[auth] could not dismiss the auth session', error);
    }
  },
};
