import type { ConfirmOptions, Dialogs } from '@shared/ui';

type TitleAndMessage = [string, string];

export interface RecordedDialogs extends Dialogs {
  alerts: TitleAndMessage[];
  confirms: ConfirmOptions[];
}

export function recordDialogs(): RecordedDialogs {
  const alerts: TitleAndMessage[] = [];
  const confirms: ConfirmOptions[] = [];
  return {
    alerts,
    confirms,
    alert: (title, message) => {
      alerts.push([title, message]);
    },
    confirmDestructive: (options) => {
      confirms.push(options);
    },
  };
}
