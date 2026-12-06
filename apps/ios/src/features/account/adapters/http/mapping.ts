import type { SignInFailureReason } from '@features/account/core/errors';

export interface SignInFailureReportWire {
  reason: SignInFailureReason;
  app_version: string;
}

export function toFailureReportWire(
  reason: SignInFailureReason,
  appVersion: string,
): SignInFailureReportWire {
  return { reason, app_version: appVersion };
}
