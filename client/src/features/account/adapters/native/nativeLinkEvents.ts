import * as Linking from 'expo-linking';

import { createLinkEvents } from '@features/account/adapters/native/linkEvents';
import type { LinkEvents } from '@features/account/ports/ports';

export const nativeLinkEvents: LinkEvents = createLinkEvents(Linking);
