export function navigateToProvider(url: string): void {
  throw new Error(`a full-page redirect to ${url} is only possible on web`);
}
