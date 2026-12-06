import type { ProxyOptions } from 'vite';

const PROXIED_PATHS = ['/auth', '/v1', '/health'];

interface HeaderSink {
  setHeader(name: string, value: string): unknown;
}

export function pointOriginAt(origin: string): (request: HeaderSink) => void {
  return (request) => {
    request.setHeader('origin', origin);
  };
}

export function proxyTo(apiUrl: string | undefined): Record<string, ProxyOptions> {
  const proxy: Record<string, ProxyOptions> = {};
  if (apiUrl === undefined || apiUrl === '') return proxy;
  const origin = new URL(apiUrl).origin;
  for (const path of PROXIED_PATHS) {
    proxy[path] = {
      target: origin,
      changeOrigin: true,
      secure: true,
      configure: (server) => {
        server.on('proxyReq', pointOriginAt(origin));
      },
    };
  }
  return proxy;
}
