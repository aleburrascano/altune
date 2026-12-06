import { __http } from '@testing/doubles/fetch.js';

export function networkOff(): void {
  __http.networkOff();
}
