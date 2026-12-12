export const CORRELATION_HEADER = 'X-Correlation-ID';

export function correlationIdOfReply(response: Pick<Response, 'headers'>): string | undefined {
  const id = response.headers.get(CORRELATION_HEADER);
  return id === null || id === '' ? undefined : id;
}
