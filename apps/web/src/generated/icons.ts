export type IconTag = 'circle' | 'ellipse' | 'line' | 'path' | 'polygon' | 'polyline' | 'rect';

export interface IconShape {
  readonly tag: IconTag;
  readonly attrs: Readonly<Record<string, string>>;
}

export type IconName =
  | 'account'
  | 'add'
  | 'addCircle'
  | 'addCircleFilled'
  | 'addToQueue'
  | 'album'
  | 'artist'
  | 'artistFilled'
  | 'cancelCircle'
  | 'cancelCircleFilled'
  | 'check'
  | 'checkCircle'
  | 'checkCircleFilled'
  | 'chevronDown'
  | 'chevronUp'
  | 'circle'
  | 'cloudDownload'
  | 'delete'
  | 'discover'
  | 'dismiss'
  | 'download'
  | 'erase'
  | 'errorCircle'
  | 'favorite'
  | 'favoriteFilled'
  | 'featured'
  | 'hide'
  | 'library'
  | 'lyrics'
  | 'more'
  | 'next'
  | 'notFound'
  | 'offline'
  | 'pause'
  | 'play'
  | 'playlist'
  | 'previous'
  | 'queue'
  | 'recent'
  | 'removeCircle'
  | 'rename'
  | 'repeatAll'
  | 'repeatOne'
  | 'replay'
  | 'retry'
  | 'retryCircle'
  | 'search'
  | 'settings'
  | 'show'
  | 'shuffle'
  | 'signOut'
  | 'sort'
  | 'theme'
  | 'track'
  | 'volumeHigh'
  | 'volumeLow';

export const ICON_SHAPES: Readonly<Record<IconName, readonly IconShape[]>> = {
  account: [
    { tag: 'path', attrs: { d: 'M17.925 20.056a6 6 0 0 0-11.851.001' } },
    { tag: 'circle', attrs: { cx: '12', cy: '11', r: '4' } },
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
  ],
  add: [
    { tag: 'path', attrs: { d: 'M5 12h14' } },
    { tag: 'path', attrs: { d: 'M12 5v14' } },
  ],
  addCircle: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M8 12h8' } },
    { tag: 'path', attrs: { d: 'M12 8v8' } },
  ],
  addCircleFilled: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M8 12h8' } },
    { tag: 'path', attrs: { d: 'M12 8v8' } },
  ],
  addToQueue: [
    { tag: 'path', attrs: { d: 'M16 5H3' } },
    { tag: 'path', attrs: { d: 'M11 12H3' } },
    { tag: 'path', attrs: { d: 'M16 19H3' } },
    { tag: 'path', attrs: { d: 'M18 9v6' } },
    { tag: 'path', attrs: { d: 'M21 12h-6' } },
  ],
  album: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M6 12c0-1.7.7-3.2 1.8-4.2' } },
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '2' } },
    { tag: 'path', attrs: { d: 'M18 12c0 1.7-.7 3.2-1.8 4.2' } },
  ],
  artist: [
    { tag: 'path', attrs: { d: 'M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2' } },
    { tag: 'circle', attrs: { cx: '12', cy: '7', r: '4' } },
  ],
  artistFilled: [
    { tag: 'path', attrs: { d: 'M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2' } },
    { tag: 'circle', attrs: { cx: '12', cy: '7', r: '4' } },
  ],
  cancelCircle: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'm15 9-6 6' } },
    { tag: 'path', attrs: { d: 'm9 9 6 6' } },
  ],
  cancelCircleFilled: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'm15 9-6 6' } },
    { tag: 'path', attrs: { d: 'm9 9 6 6' } },
  ],
  check: [{ tag: 'path', attrs: { d: 'M20 6 9 17l-5-5' } }],
  checkCircle: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'm16 9-5.5 5.5L8 12' } },
  ],
  checkCircleFilled: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'm16 9-5.5 5.5L8 12' } },
  ],
  chevronDown: [{ tag: 'path', attrs: { d: 'm6 9 6 6 6-6' } }],
  chevronUp: [{ tag: 'path', attrs: { d: 'm18 15-6-6-6 6' } }],
  circle: [{ tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } }],
  cloudDownload: [
    { tag: 'path', attrs: { d: 'M12 21v-8' } },
    { tag: 'path', attrs: { d: 'M5 16.748A7 7 0 1 1 15.71 9h1.79a4.5 4.5 0 0 1 1.5 8.742' } },
    { tag: 'path', attrs: { d: 'm9 18 3 3 3-3' } },
  ],
  delete: [
    { tag: 'path', attrs: { d: 'M10 11v6' } },
    { tag: 'path', attrs: { d: 'M14 11v6' } },
    { tag: 'path', attrs: { d: 'M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6' } },
    { tag: 'path', attrs: { d: 'M3 6h18' } },
    { tag: 'path', attrs: { d: 'M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2' } },
  ],
  discover: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    {
      tag: 'path',
      attrs: {
        d: 'm16.24 7.76-1.804 5.411a2 2 0 0 1-1.265 1.265L7.76 16.24l1.804-5.411a2 2 0 0 1 1.265-1.265z',
      },
    },
  ],
  dismiss: [
    { tag: 'path', attrs: { d: 'M18 6 6 18' } },
    { tag: 'path', attrs: { d: 'm6 6 12 12' } },
  ],
  download: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M12 8v8' } },
    { tag: 'path', attrs: { d: 'm8 12 4 4 4-4' } },
  ],
  erase: [
    {
      tag: 'path',
      attrs: {
        d: 'M21 21H8a2 2 0 0 1-1.42-.587l-3.994-3.999a2 2 0 0 1 0-2.828l10-10a2 2 0 0 1 2.829 0l5.999 6a2 2 0 0 1 0 2.828L12.834 21',
      },
    },
    { tag: 'path', attrs: { d: 'm5.082 11.09 8.828 8.828' } },
  ],
  errorCircle: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'line', attrs: { x1: '12', x2: '12', y1: '8', y2: '12' } },
    { tag: 'line', attrs: { x1: '12', x2: '12.01', y1: '16', y2: '16' } },
  ],
  favorite: [
    {
      tag: 'path',
      attrs: {
        d: 'M2 9.5a5.5 5.5 0 0 1 9.591-3.676.56.56 0 0 0 .818 0A5.49 5.49 0 0 1 22 9.5c0 2.29-1.5 4-3 5.5l-5.492 5.313a2 2 0 0 1-3 .019L5 15c-1.5-1.5-3-3.2-3-5.5',
      },
    },
  ],
  favoriteFilled: [
    {
      tag: 'path',
      attrs: {
        d: 'M2 9.5a5.5 5.5 0 0 1 9.591-3.676.56.56 0 0 0 .818 0A5.49 5.49 0 0 1 22 9.5c0 2.29-1.5 4-3 5.5l-5.492 5.313a2 2 0 0 1-3 .019L5 15c-1.5-1.5-3-3.2-3-5.5',
      },
    },
  ],
  featured: [
    {
      tag: 'path',
      attrs: {
        d: 'M11.017 2.814a1 1 0 0 1 1.966 0l1.051 5.558a2 2 0 0 0 1.594 1.594l5.558 1.051a1 1 0 0 1 0 1.966l-5.558 1.051a2 2 0 0 0-1.594 1.594l-1.051 5.558a1 1 0 0 1-1.966 0l-1.051-5.558a2 2 0 0 0-1.594-1.594l-5.558-1.051a1 1 0 0 1 0-1.966l5.558-1.051a2 2 0 0 0 1.594-1.594z',
      },
    },
    { tag: 'path', attrs: { d: 'M20 2v4' } },
    { tag: 'path', attrs: { d: 'M22 4h-4' } },
    { tag: 'circle', attrs: { cx: '4', cy: '20', r: '2' } },
  ],
  hide: [
    {
      tag: 'path',
      attrs: {
        d: 'M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.8 10.8 0 0 1-1.444 2.49',
      },
    },
    { tag: 'path', attrs: { d: 'M14.084 14.158a3 3 0 0 1-4.242-4.242' } },
    {
      tag: 'path',
      attrs: {
        d: 'M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143',
      },
    },
    { tag: 'path', attrs: { d: 'm2 2 20 20' } },
  ],
  library: [
    { tag: 'path', attrs: { d: 'm16 6 4 14' } },
    { tag: 'path', attrs: { d: 'M12 6v14' } },
    { tag: 'path', attrs: { d: 'M8 8v12' } },
    { tag: 'path', attrs: { d: 'M4 4v16' } },
  ],
  lyrics: [
    { tag: 'path', attrs: { d: 'M17 5H3' } },
    { tag: 'path', attrs: { d: 'M21 12H8' } },
    { tag: 'path', attrs: { d: 'M21 19H8' } },
    { tag: 'path', attrs: { d: 'M3 12v7' } },
  ],
  more: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '1' } },
    { tag: 'circle', attrs: { cx: '19', cy: '12', r: '1' } },
    { tag: 'circle', attrs: { cx: '5', cy: '12', r: '1' } },
  ],
  next: [
    { tag: 'path', attrs: { d: 'M21 4v16' } },
    {
      tag: 'path',
      attrs: {
        d: 'M6.029 4.285A2 2 0 0 0 3 6v12a2 2 0 0 0 3.029 1.715l9.997-5.998a2 2 0 0 0 .003-3.432z',
      },
    },
  ],
  notFound: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M9 9.5a3 2.5 0 0 1 6 0c0 2-2 2-3 3.5' } },
    { tag: 'path', attrs: { d: 'M12 17h.01' } },
  ],
  offline: [
    { tag: 'path', attrs: { d: 'M12 20h.01' } },
    { tag: 'path', attrs: { d: 'M8.5 16.429a5 5 0 0 1 7 0' } },
    { tag: 'path', attrs: { d: 'M5 12.859a10 10 0 0 1 5.17-2.69' } },
    { tag: 'path', attrs: { d: 'M19 12.859a10 10 0 0 0-2.007-1.523' } },
    { tag: 'path', attrs: { d: 'M2 8.82a15 15 0 0 1 4.177-2.643' } },
    { tag: 'path', attrs: { d: 'M22 8.82a15 15 0 0 0-11.288-3.764' } },
    { tag: 'path', attrs: { d: 'm2 2 20 20' } },
  ],
  pause: [
    { tag: 'rect', attrs: { x: '14', y: '3', width: '5', height: '18', rx: '1' } },
    { tag: 'rect', attrs: { x: '5', y: '3', width: '5', height: '18', rx: '1' } },
  ],
  play: [
    {
      tag: 'path',
      attrs: {
        d: 'M5 5a2 2 0 0 1 3.008-1.728l11.997 6.998a2 2 0 0 1 .003 3.458l-12 7A2 2 0 0 1 5 19z',
      },
    },
  ],
  playlist: [
    { tag: 'path', attrs: { d: 'M16 5H3' } },
    { tag: 'path', attrs: { d: 'M11 12H3' } },
    { tag: 'path', attrs: { d: 'M11 19H3' } },
    { tag: 'path', attrs: { d: 'M21 16V5' } },
    { tag: 'circle', attrs: { cx: '18', cy: '16', r: '3' } },
  ],
  previous: [
    {
      tag: 'path',
      attrs: {
        d: 'M17.971 4.285A2 2 0 0 1 21 6v12a2 2 0 0 1-3.029 1.715l-9.997-5.998a2 2 0 0 1-.003-3.432z',
      },
    },
    { tag: 'path', attrs: { d: 'M3 20V4' } },
  ],
  queue: [
    { tag: 'path', attrs: { d: 'M3 5h.01' } },
    { tag: 'path', attrs: { d: 'M3 12h.01' } },
    { tag: 'path', attrs: { d: 'M3 19h.01' } },
    { tag: 'path', attrs: { d: 'M8 5h13' } },
    { tag: 'path', attrs: { d: 'M8 12h13' } },
    { tag: 'path', attrs: { d: 'M8 19h13' } },
  ],
  recent: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M12 6v6l4 2' } },
  ],
  removeCircle: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M8 12h8' } },
  ],
  rename: [
    {
      tag: 'path',
      attrs: {
        d: 'M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z',
      },
    },
    { tag: 'path', attrs: { d: 'm15 5 4 4' } },
  ],
  repeatAll: [
    { tag: 'path', attrs: { d: 'm17 2 4 4-4 4' } },
    { tag: 'path', attrs: { d: 'M3 11v-1a4 4 0 0 1 4-4h14' } },
    { tag: 'path', attrs: { d: 'm7 22-4-4 4-4' } },
    { tag: 'path', attrs: { d: 'M21 13v1a4 4 0 0 1-4 4H3' } },
  ],
  repeatOne: [
    { tag: 'path', attrs: { d: 'm17 2 4 4-4 4' } },
    { tag: 'path', attrs: { d: 'M3 11v-1a4 4 0 0 1 4-4h14' } },
    { tag: 'path', attrs: { d: 'm7 22-4-4 4-4' } },
    { tag: 'path', attrs: { d: 'M21 13v1a4 4 0 0 1-4 4H3' } },
    { tag: 'path', attrs: { d: 'M11 10h1v4' } },
  ],
  replay: [
    { tag: 'path', attrs: { d: 'M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8' } },
    { tag: 'path', attrs: { d: 'M3 3v5h5' } },
  ],
  retry: [
    { tag: 'path', attrs: { d: 'M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8' } },
    { tag: 'path', attrs: { d: 'M21 3v5h-5' } },
  ],
  retryCircle: [
    { tag: 'path', attrs: { d: 'M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8' } },
    { tag: 'path', attrs: { d: 'M21 3v5h-5' } },
  ],
  search: [
    { tag: 'path', attrs: { d: 'm21 21-4.34-4.34' } },
    { tag: 'circle', attrs: { cx: '11', cy: '11', r: '8' } },
  ],
  settings: [
    {
      tag: 'path',
      attrs: {
        d: 'M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915',
      },
    },
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '3' } },
  ],
  show: [
    {
      tag: 'path',
      attrs: {
        d: 'M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0',
      },
    },
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '3' } },
  ],
  shuffle: [
    { tag: 'path', attrs: { d: 'm18 14 4 4-4 4' } },
    { tag: 'path', attrs: { d: 'm18 2 4 4-4 4' } },
    { tag: 'path', attrs: { d: 'M2 18h1.973a4 4 0 0 0 3.3-1.7l5.454-8.6a4 4 0 0 1 3.3-1.7H22' } },
    { tag: 'path', attrs: { d: 'M2 6h1.972a4 4 0 0 1 3.6 2.2' } },
    { tag: 'path', attrs: { d: 'M22 18h-6.041a4 4 0 0 1-3.3-1.8l-.359-.45' } },
  ],
  signOut: [
    { tag: 'path', attrs: { d: 'm16 17 5-5-5-5' } },
    { tag: 'path', attrs: { d: 'M21 12H9' } },
    { tag: 'path', attrs: { d: 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4' } },
  ],
  sort: [
    { tag: 'path', attrs: { d: 'm21 16-4 4-4-4' } },
    { tag: 'path', attrs: { d: 'M17 20V4' } },
    { tag: 'path', attrs: { d: 'm3 8 4-4 4 4' } },
    { tag: 'path', attrs: { d: 'M7 4v16' } },
  ],
  theme: [
    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '10' } },
    { tag: 'path', attrs: { d: 'M12 18a6 6 0 0 0 0-12z' } },
  ],
  track: [
    { tag: 'path', attrs: { d: 'm19 6-5.2-3.9a.5.5 0 0 0-.8.4V18' } },
    { tag: 'circle', attrs: { cx: '9', cy: '18', r: '4' } },
  ],
  volumeHigh: [
    {
      tag: 'path',
      attrs: {
        d: 'M11 4.702a.705.705 0 0 0-1.203-.498L6.413 7.587A1.4 1.4 0 0 1 5.416 8H3a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2.416a1.4 1.4 0 0 1 .997.413l3.383 3.384A.705.705 0 0 0 11 19.298z',
      },
    },
    { tag: 'path', attrs: { d: 'M16 9a5 5 0 0 1 0 6' } },
    { tag: 'path', attrs: { d: 'M19.364 18.364a9 9 0 0 0 0-12.728' } },
  ],
  volumeLow: [
    {
      tag: 'path',
      attrs: {
        d: 'M11 4.702a.705.705 0 0 0-1.203-.498L6.413 7.587A1.4 1.4 0 0 1 5.416 8H3a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2.416a1.4 1.4 0 0 1 .997.413l3.383 3.384A.705.705 0 0 0 11 19.298z',
      },
    },
  ],
};
