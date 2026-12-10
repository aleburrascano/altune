import type { SignInFailureReason } from '@features/account/core/errors';
import type { Override, WireSchemas } from '@shared/wire';

type SignInFailureReportWire = Override<
  WireSchemas['AuthFailureRequest'],
  'reason',
  SignInFailureReason
>;

export function toFailureReportWire(
  reason: SignInFailureReason,
  appVersion: string,
): SignInFailureReportWire {
  return { reason, app_version: appVersion };
}
