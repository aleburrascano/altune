export type ApiFetch = (input: string, init?: RequestInit) => Promise<Response>;

export type AccessToken = () => Promise<string | null>;

export type ApiQuery = Readonly<Record<string, string | number | undefined>>;

export type ApiWriteMethod = 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export type ApiHeaders = Readonly<Record<string, string>>;

export interface ApiClient {
  get(
    path: string,
    query: ApiQuery,
    signal?: AbortSignal,
    correlationId?: string,
  ): Promise<unknown>;
  send(
    method: ApiWriteMethod,
    path: string,
    body?: unknown,
    headers?: ApiHeaders,
    correlationId?: string,
  ): Promise<unknown>;
}
