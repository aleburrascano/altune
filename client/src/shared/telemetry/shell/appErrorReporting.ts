import {
  chainUncaughtErrorHandler,
  runtimeErrorHandlers,
} from '@shared/telemetry/adapters/runtime/uncaughtErrors';
import {
  chainWindowUncaughtErrors,
  chainWindowUnhandledRejections,
  runtimeWindow,
} from '@shared/telemetry/adapters/runtime/windowErrors';
import { installGlobalErrorReporting } from '@shared/telemetry/shell/currentTelemetry';

export function installAppErrorReporting(): void {
  const globalWindow = runtimeWindow();
  const chainRuntimeErrors = chainUncaughtErrorHandler(runtimeErrorHandlers());
  const chainWindowErrors = chainWindowUncaughtErrors(globalWindow);
  installGlobalErrorReporting((onError) => {
    chainRuntimeErrors(onError);
    chainWindowErrors(onError);
  }, chainWindowUnhandledRejections(globalWindow));
}
