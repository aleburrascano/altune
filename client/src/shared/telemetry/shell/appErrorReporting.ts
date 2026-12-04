import {
  chainUncaughtErrorHandler,
  runtimeErrorHandlers,
} from '@shared/telemetry/adapters/runtime/uncaughtErrors';
import {
  chainWindowUncaughtErrors,
  chainWindowUnhandledRejections,
  runtimeWindow,
} from '@shared/telemetry/adapters/runtime/windowErrors';
import type { Telemetry } from '@shared/telemetry/shell/telemetry';

export function installAppErrorReporting({
  installGlobalErrorReporting,
}: Pick<Telemetry, 'installGlobalErrorReporting'>): void {
  const globalWindow = runtimeWindow();
  const chainRuntimeErrors = chainUncaughtErrorHandler(runtimeErrorHandlers());
  const chainWindowErrors = chainWindowUncaughtErrors(globalWindow);
  installGlobalErrorReporting((onError) => {
    chainRuntimeErrors(onError);
    chainWindowErrors(onError);
  }, chainWindowUnhandledRejections(globalWindow));
}
