type ErrorHandler = (error: unknown, isFatal?: boolean) => void;

interface GlobalErrorHandlers {
  getGlobalHandler: () => ErrorHandler;
  setGlobalHandler: (onUncaught: ErrorHandler) => void;
}

const noGlobalErrorHandlers: GlobalErrorHandlers = {
  getGlobalHandler: () => () => undefined,
  setGlobalHandler: () => undefined,
};

function isGlobalErrorHandlers(value: unknown): value is GlobalErrorHandlers {
  return (
    typeof value === 'object' &&
    value !== null &&
    'getGlobalHandler' in value &&
    typeof value.getGlobalHandler === 'function' &&
    'setGlobalHandler' in value &&
    typeof value.setGlobalHandler === 'function'
  );
}

export function runtimeErrorHandlers(host: object = globalThis): GlobalErrorHandlers {
  const candidate: unknown = 'ErrorUtils' in host ? host.ErrorUtils : undefined;
  return isGlobalErrorHandlers(candidate) ? candidate : noGlobalErrorHandlers;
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
