import type { FileStore } from '@shared/files/ports/fileStore';
import { openWebFileStore } from '@shared/files/adapters/storage/webFileStore';

export const deviceFileStore: FileStore = openWebFileStore();
