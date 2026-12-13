export { createBrowserScheduler } from '@features/download/adapters/browser/scheduler';
export { createHttpAcquisitionPort } from '@features/download/adapters/http/acquisitionHttp';
export { createHttpStreamOpener } from '@features/download/adapters/http/streamHttp';
export type {
  AcquisitionPort,
  DownloadsService,
  Scheduler,
  StreamOpener,
  StreamRequest,
} from '@features/download/ports/downloadPorts';
export { createDownloadsService } from '@features/download/shell/downloadsService';
export { DownloadsDock } from '@features/download/view/DownloadsDock';
export { DownloadsProvider } from '@features/download/view/DownloadsProvider';
export { DownloadsStrip } from '@features/download/view/PhoneStrip';
export { DownloadsCard } from '@features/download/view/RailCard';
