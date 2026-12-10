import { createOutboxStore } from '@shared/telemetry';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';

function ignoreWarning(): void {}

export function memoryOutboxStore() {
  return createOutboxStore(createMemoryFileStore(), { warn: ignoreWarning });
}
