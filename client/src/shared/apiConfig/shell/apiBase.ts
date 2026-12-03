import { resolveApiBase, type BuildMode } from '@shared/apiConfig/core/config';

const BASE_BEFORE_THE_APP_INSTALLS_ONE = resolveApiBase(undefined, 'dev');

let installed: string | undefined;

export function installApiBase(value: string | undefined, mode: BuildMode): void {
  installed = resolveApiBase(value, mode);
}

export function apiBase(): string {
  return installed ?? BASE_BEFORE_THE_APP_INSTALLS_ONE;
}
