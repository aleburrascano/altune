type ErrorHandler = (error: unknown, isFatal?: boolean) => void;

type GlobalErrorHandlers = {
  getGlobalHandler: () => ErrorHandler;
  setGlobalHandler: (onUncaught: ErrorHandler) => void;
};

type RuntimeHost = { ErrorUtils?: GlobalErrorHandlers };

const noGlobalErrorHandlers: GlobalErrorHandlers = {
  getGlobalHandler: () => () => undefined,
  setGlobalHandler: () => undefined,
};

export function runtimeErrorHandlers(
  host: RuntimeHost = globalThis as RuntimeHost,
): GlobalErrorHandlers {
  return host.ErrorUtils ?? noGlobalErrorHandlers;
}

export function chainUncaughtErrorHandler(
  handlers: GlobalErrorHandlers,
): (onError: (error: unknown) => void) => void {
  return (onError) => {
    const previousHandler = handlers.getGlobalHandler();
    handlers.setGlobalHandler((error, isFatal) => {
      onError(error);
      previousHandler(error, isFatal);
    });
  };
}
