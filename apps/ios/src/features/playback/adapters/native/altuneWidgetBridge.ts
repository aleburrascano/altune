import { reloadWidget, writeCoverFromUrl, writeSnapshot } from '@modules/altune-widget';

import type { WidgetBridge } from '@features/playback/ports/ports';

export const altuneWidgetBridge: WidgetBridge = { writeSnapshot, writeCoverFromUrl, reloadWidget };
