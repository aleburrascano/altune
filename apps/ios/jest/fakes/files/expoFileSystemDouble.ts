import * as FileSystem from 'expo-file-system';

export interface DownloadProgress {
  bytesWritten: number;
  totalBytes: number;
}

export interface DownloadOptions {
  signal?: AbortSignal;
  onProgress?: (data: DownloadProgress) => void;
}

export interface DownloadTarget {
  uri: string;
}

export interface DownloadedFile {
  uri: string;
}

export type Download = (
  url: string,
  dest: DownloadTarget,
  options?: DownloadOptions,
) => Promise<DownloadedFile>;

export interface DownloadCall {
  url: string;
  uri: string;
}

export type FsFailureKind =
  'write' | 'read' | 'delete' | 'download' | 'createDirectory' | 'list' | 'move';

export interface FileSystemDouble {
  reset(): void;
  seedDirectory(uri: string): void;
  seedFile(uri: string, contents: string): void;
  readFile(uri: string): string | undefined;
  allFiles(): Record<string, string>;
  failNext(kind: FsFailureKind, error?: unknown, uri?: string): void;
  setAvailableDiskSpace(bytes: number): void;
  reportNextDownloadProgress(...progress: DownloadProgress[]): void;
  scriptNextDownload(download: Download): void;
  scriptDownloads(download: Download | undefined): void;
  completeDownload: Download;
  downloads(): DownloadCall[];
}

function isFileSystemDouble(value: unknown): value is FileSystemDouble {
  return typeof value === 'object' && value !== null && 'seedFile' in value && 'failNext' in value;
}

export function fileSystemDoubleOf(module: unknown): FileSystemDouble {
  const candidate: unknown = Reflect.get(Object(module), '__fs');
  if (isFileSystemDouble(candidate)) return candidate;
  throw new Error('expo-file-system is not the jest double');
}

export const fileSystemDouble = fileSystemDoubleOf(FileSystem);
