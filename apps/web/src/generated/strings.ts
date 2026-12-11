interface DownloadBarAllFailedTitleArgs {
  readonly count: number;
}

interface DownloadBarAndFailedTitleArgs {
  readonly summary: string;
  readonly count: number;
}

interface DownloadBarManyTitleArgs {
  readonly count: number;
}

interface DownloadBarOneTitleArgs {
  readonly title: string;
}

interface DownloadBarSummaryLabelArgs {
  readonly heading: string;
  readonly phase: string;
}

interface DownloadRetryLabelArgs {
  readonly title: string;
}

interface LibraryAddToPlaylistAddedStatusArgs {
  readonly count: number;
  readonly name: string;
}

interface LibraryAddToPlaylistAlreadyThereStatusArgs {
  readonly count: number;
  readonly name: string;
}

interface LibraryAddToPlaylistCreatedStatusArgs {
  readonly name: string;
}

interface LibraryAddToPlaylistOptionActionArgs {
  readonly name: string;
}

interface LibraryAddToPlaylistSkippedStatusArgs {
  readonly count: number;
}

interface LibraryAddTracksActionArgs {
  readonly count: number;
}

interface LibraryAddTracksTitleArgs {
  readonly name: string;
}

interface LibraryDocumentTitleArgs {
  readonly title: string;
}

interface LibraryFeaturedArtistsUpdatedStatusArgs {
  readonly updated: number;
  readonly scanned: number;
}

interface LibraryFeaturingDocumentTitleArgs {
  readonly title: string;
}

interface LibraryFeaturingEmptyArgs {
  readonly name: string;
}

interface LibraryFeaturingExploreActionArgs {
  readonly name: string;
}

interface LibraryPlaylistDeleteConfirmArgs {
  readonly name: string;
}

interface LibraryPlaylistRemoveTrackConfirmArgs {
  readonly track: string;
  readonly playlist: string;
}

interface LibraryPlaylistRemoveTrackLabelArgs {
  readonly title: string;
}

interface LibraryPlaylistSummaryBodyArgs {
  readonly tracks: string;
  readonly minutes: number;
}

interface LibrarySearchShortBodyArgs {
  readonly count: number;
}

interface LibrarySelectionDeleteConfirmArgs {
  readonly count: number;
}

interface LibrarySelectionSelectedStatusArgs {
  readonly count: number;
}

interface LibraryTrackAddToPlaylistLabelArgs {
  readonly title: string;
}

interface LibraryTrackDeleteConfirmArgs {
  readonly track: string;
}

interface LibraryTrackDeleteLabelArgs {
  readonly title: string;
}

interface LibraryTrackPlayLabelArgs {
  readonly title: string;
}

interface LibraryTrackPlayNextLabelArgs {
  readonly title: string;
}

interface LibraryTrackQueueLabelArgs {
  readonly title: string;
}

interface LibraryTrackRetryLabelArgs {
  readonly title: string;
}

interface LibraryTrackSelectLabelArgs {
  readonly title: string;
}

interface LibraryTracksCountArgs {
  readonly count: number;
}

interface PlaybackLyricsCreditsWritersBodyArgs {
  readonly writers: string;
}

interface PlaybackMiniOpenLabelArgs {
  readonly title: string;
}

interface PlaybackQueueEarlierLabelArgs {
  readonly title: string;
}

interface PlaybackQueueLaterLabelArgs {
  readonly title: string;
}

interface PlaybackQueuePlayLabelArgs {
  readonly title: string;
}

interface PlaybackQueueRemoveLabelArgs {
  readonly title: string;
}

interface PlaybackScrubberProgressLabelArgs {
  readonly position: string;
  readonly duration: string;
}

interface PlaybackSleepDurationTitleArgs {
  readonly minutes: number;
}

interface PlaybackSleepLeftStatusArgs {
  readonly minutes: number;
}

interface PlaybackSleepPausingStatusArgs {
  readonly minutes: number;
}

interface SearchAlbumPlayAllActionArgs {
  readonly count: number;
}

interface SearchAlbumReleasedBodyArgs {
  readonly year: string;
}

interface SearchAlbumSaveAllActionArgs {
  readonly count: number;
}

interface SearchAlbumSaveAllLabelArgs {
  readonly count: number;
}

interface SearchAlbumSavedStatusArgs {
  readonly count: number;
}

interface SearchFavoriteAddLabelArgs {
  readonly title: string;
}

interface SearchFavoriteRemoveLabelArgs {
  readonly title: string;
}

interface SearchHitPreviewLabelArgs {
  readonly title: string;
}

interface SearchLibraryCountArgs {
  readonly count: number;
}

interface SearchOwnedCountBodyArgs {
  readonly count: number;
}

interface SearchOwnedPartialBodyArgs {
  readonly owned: number;
  readonly total: number;
}

interface SearchResultsCorrectedStatusArgs {
  readonly query: string;
}

interface SearchResultsCountArgs {
  readonly count: number;
}

interface SearchResultsNoMatchEmptyArgs {
  readonly query: string;
}

interface SearchResultsOriginalActionArgs {
  readonly query: string;
}

interface SearchResultsPartialCountArgs {
  readonly count: number;
}

interface SearchSaveAddLabelArgs {
  readonly title: string;
}

interface SearchSaveRetryLabelArgs {
  readonly title: string;
}

interface SearchSaveSavedLabelArgs {
  readonly title: string;
}

interface SearchSaveSavingLabelArgs {
  readonly title: string;
}

interface SearchTopMatchNoMatchEmptyArgs {
  readonly name: string;
}

interface SearchTrackFeaturingLabelArgs {
  readonly name: string;
}

interface SearchUnreleasedBackActionArgs {
  readonly name: string;
}

interface SearchUnreleasedGeniusActionArgs {
  readonly title: string;
}

interface SearchUnreleasedListNoMatchEmptyArgs {
  readonly query: string;
}

interface SearchUnreleasedOpenLabelArgs {
  readonly title: string;
  readonly host: string;
}

interface SearchUnreleasedOpenWebLabelArgs {
  readonly title: string;
}

interface SearchUnreleasedSeeAllCountActionArgs {
  readonly count: number;
}

interface SearchVersionsCountArgs {
  readonly count: number;
}

interface SearchVersionsListLabelArgs {
  readonly title: string;
}

interface SearchVersionsShowLabelArgs {
  readonly count: number;
  readonly title: string;
}

export const strings = {
  account: {
    backToSignIn: {
      action: 'Back to sign in',
    },
    checkEmail: {
      title: 'Check your email',
    },
    confirmLink: {
      status: 'Confirming your email…',
    },
    confirmNewPasswordField: {
      title: 'Confirm new password',
    },
    confirmPasswordField: {
      title: 'Confirm password',
    },
    divider: {
      body: 'or',
    },
    emailField: {
      title: 'Email',
    },
    forgotPassword: {
      action: 'Forgot password?',
    },
    google: {
      action: 'Continue with Google',
      pending: {
        status: 'Opening Google…',
      },
    },
    invalidLink: {
      action: 'Request a new link',
      title: "This link isn't valid",
    },
    linkFailed: {
      title: "This link didn't work",
    },
    newPassword: {
      action: 'Update password',
      pending: {
        status: 'Updating…',
      },
      title: 'Choose a new password',
    },
    newPasswordField: {
      title: 'New password',
    },
    oauthLink: {
      status: 'Signing you in…',
    },
    otherWays: {
      label: 'Other ways to sign in',
    },
    passwordField: {
      title: 'Password',
    },
    passwordUpdated: {
      action: 'Continue to Altune',
      title: 'Password updated',
    },
    recoveryLink: {
      status: 'Checking your reset link…',
    },
    resetRequest: {
      action: 'Send reset link',
      body: "Enter your email and we'll send you a link to choose a new password.",
      pending: {
        status: 'Sending…',
      },
      sent: {
        body: "If an account exists for that email, we've sent a reset link. Check your email and follow it to choose a new password.",
      },
      title: 'Reset your password',
    },
    signIn: {
      action: 'Sign in',
      pending: {
        status: 'Signing in…',
      },
      prompt: {
        body: 'No account?',
      },
      title: 'Sign in',
    },
    signOut: {
      action: 'Sign out',
      confirm: 'Sign out of Altune?',
      dialog: {
        label: 'Confirm sign out',
      },
      pending: {
        status: 'Signing out…',
      },
    },
    signUp: {
      action: 'Sign up',
      pending: {
        status: 'Signing up…',
      },
      prompt: {
        body: 'Have an account?',
      },
      sent: {
        body: "We've sent you a link to confirm your account. Open it on this device to finish signing up.",
      },
      title: 'Create your account',
    },
  },
  app: {
    frame: {
      brand: {
        title: 'Altune',
      },
      nav: {
        label: 'Main',
      },
    },
    notFound: {
      body: 'There is nothing at this address.',
      home: {
        action: 'Go to Home',
      },
      title: 'Page not found',
    },
    nothingToPlay: {
      status: 'There is nothing to play yet.',
    },
    splash: {
      status: 'Loading…',
    },
    staging: {
      notice: {
        body: 'Staging. Everything here is wiped every night. Use altune.app.',
      },
    },
  },
  common: {
    cancel: {
      action: 'Cancel',
    },
    retry: {
      action: 'Try again',
    },
    working: {
      status: 'Working…',
    },
  },
  download: {
    bar: {
      allFailed: {
        title: (a: DownloadBarAllFailedTitleArgs) => `${a.count} failed`,
      },
      andFailed: {
        title: (a: DownloadBarAndFailedTitleArgs) => `${a.summary}, ${a.count} failed`,
      },
      done: {
        title: 'Done',
      },
      interrupted: {
        status: 'Live download updates are interrupted. Reconnecting…',
      },
      many: {
        title: (a: DownloadBarManyTitleArgs) =>
          a.count === 1 ? `Downloading ${a.count} song` : `Downloading ${a.count} songs`,
      },
      one: {
        title: (a: DownloadBarOneTitleArgs) => `Downloading "${a.title}"`,
      },
      open: {
        hint: 'Open the downloads list.',
      },
      summary: {
        label: (a: DownloadBarSummaryLabelArgs) => `${a.heading}. ${a.phase}`,
      },
      unnamed: {
        title: 'Downloading "song"',
      },
    },
    entry: {
      untitled: {
        title: 'Song',
      },
    },
    list: {
      close: {
        action: 'Close',
      },
      title: 'Downloads',
    },
    phase: {
      done: {
        status: 'Done',
      },
      downloading: {
        status: 'Downloading…',
      },
      failed: {
        status: 'Failed',
      },
      finding: {
        status: 'Finding source…',
      },
      finishing: {
        status: 'Finishing up…',
      },
    },
    retry: {
      action: 'Retry',
      label: (a: DownloadRetryLabelArgs) => `Retry downloading ${a.title}`,
      pending: {
        status: 'Retrying…',
      },
      untitled: {
        label: 'Retry downloading this song',
      },
    },
  },
  library: {
    addToPlaylist: {
      action: 'Add to playlist',
      added: {
        status: (a: LibraryAddToPlaylistAddedStatusArgs) =>
          a.count === 1 ? `Added to ${a.name}.` : `Added ${a.count} songs to ${a.name}.`,
      },
      alreadyThere: {
        status: (a: LibraryAddToPlaylistAlreadyThereStatusArgs) =>
          a.count === 1
            ? `Already in ${a.name}.`
            : `All ${a.count} songs were already in ${a.name}.`,
      },
      created: {
        status: (a: LibraryAddToPlaylistCreatedStatusArgs) => `Created ${a.name}.`,
      },
      done: {
        action: 'Done',
      },
      empty: 'You have no playlists yet. Make one above.',
      loading: {
        status: 'Loading your playlists…',
      },
      option: {
        action: (a: LibraryAddToPlaylistOptionActionArgs) => `Add to ${a.name}`,
      },
      skipped: {
        status: (a: LibraryAddToPlaylistSkippedStatusArgs) => `${a.count} already there.`,
      },
      title: 'Add to playlist',
    },
    addTracks: {
      action: (a: LibraryAddTracksActionArgs) =>
        a.count === 1 ? `Add ${a.count} song` : `Add ${a.count} songs`,
      empty: 'Your library has no songs yet.',
      inPlaylist: {
        status: 'In playlist',
      },
      pending: {
        status: 'Adding…',
      },
      search: {
        title: 'Search your songs',
      },
      title: (a: LibraryAddTracksTitleArgs) => `Add songs to ${a.name}`,
    },
    album: {
      back: {
        action: 'Back to albums',
      },
      empty: 'Nothing from this album is in your library.',
      fallback: {
        title: 'Album',
      },
    },
    albums: {
      empty: 'No albums yet. Save an album to see it.',
      loading: {
        status: 'Loading your albums…',
      },
      noMatch: {
        empty: 'No albums match.',
      },
    },
    artist: {
      back: {
        action: 'Back to artists',
      },
      empty: 'Nothing from this artist is in your library.',
      fallback: {
        title: 'Artist',
      },
    },
    artists: {
      empty: 'No artists yet. Save a song to see its artist.',
      loading: {
        status: 'Loading your artists…',
      },
      noMatch: {
        empty: 'No artists match.',
      },
    },
    back: {
      action: 'Back',
    },
    backToLibrary: {
      action: 'Back to library',
    },
    chip: {
      albums: {
        title: 'Albums',
      },
      artists: {
        title: 'Artists',
      },
      playlists: {
        title: 'Playlists',
      },
      tracks: {
        title: 'Songs',
      },
    },
    chips: {
      label: 'Library sections',
    },
    delete: {
      action: 'Delete',
    },
    document: {
      title: (a: LibraryDocumentTitleArgs) => `${a.title} · Altune`,
    },
    featuredArtists: {
      updated: {
        status: (a: LibraryFeaturedArtistsUpdatedStatusArgs) =>
          `Updated ${a.updated} of ${a.scanned} songs.`,
      },
    },
    featuring: {
      document: {
        title: (a: LibraryFeaturingDocumentTitleArgs) => `Featuring ${a.title} · Altune`,
      },
      empty: (a: LibraryFeaturingEmptyArgs) => `Nothing in your library featuring ${a.name} yet.`,
      explore: {
        action: (a: LibraryFeaturingExploreActionArgs) => `Search for ${a.name}`,
      },
      loading: {
        status: 'Loading songs…',
      },
      searching: {
        status: 'Searching…',
      },
      thisArtist: {
        title: 'this artist',
      },
      title: 'Featuring',
      unknown: {
        title: 'Unknown artist',
      },
    },
    loadMore: {
      action: 'Load more',
    },
    loading: {
      status: 'Loading…',
    },
    name: {
      create: {
        action: 'Create',
      },
      createAndAdd: {
        action: 'Create and add',
      },
      field: {
        title: 'Playlist name',
      },
      saving: {
        status: 'Saving…',
      },
    },
    playAll: {
      action: 'Play all',
    },
    playlist: {
      addTracks: {
        action: 'Add songs',
      },
      delete: {
        action: 'Delete playlist',
        confirm: (a: LibraryPlaylistDeleteConfirmArgs) =>
          `Delete ${a.name}? The songs stay in your library.`,
        title: 'Delete playlist',
      },
      empty: 'This playlist is empty. Add songs from your library.',
      loading: {
        status: 'Loading the playlist…',
      },
      new: {
        action: 'New playlist',
        title: 'New playlist',
      },
      removeTrack: {
        action: 'Remove',
        confirm: (a: LibraryPlaylistRemoveTrackConfirmArgs) =>
          `Remove ${a.track} from ${a.playlist}?`,
        label: (a: LibraryPlaylistRemoveTrackLabelArgs) => `Remove ${a.title}`,
        title: 'Remove from playlist',
      },
      rename: {
        action: 'Rename',
        title: 'Rename playlist',
      },
      screen: {
        label: 'Playlist',
      },
      summary: {
        body: (a: LibraryPlaylistSummaryBodyArgs) => `${a.tracks} · ${a.minutes} min`,
      },
    },
    playlists: {
      empty: 'No playlists yet. Make one with New playlist.',
      loading: {
        status: 'Loading your playlists…',
      },
    },
    queue: {
      last: {
        action: 'Add to queue',
      },
      next: {
        action: 'Play next',
      },
    },
    screen: {
      title: 'Library',
    },
    search: {
      clear: {
        action: 'Clear',
      },
      field: {
        label: 'Search your library',
      },
      placeholder: 'Search your library',
      short: {
        body: (a: LibrarySearchShortBodyArgs) => `Type at least ${a.count} characters to search.`,
      },
    },
    searchHistory: {
      cleared: {
        status: 'Search history cleared.',
      },
    },
    select: {
      action: 'Select',
    },
    selection: {
      delete: {
        confirm: (a: LibrarySelectionDeleteConfirmArgs) =>
          a.count === 1
            ? `Delete ${a.count} song from your library? This cannot be undone.`
            : `Delete ${a.count} songs from your library? This cannot be undone.`,
        title: 'Delete songs',
      },
      deselectAll: {
        action: 'Deselect all',
      },
      selectAll: {
        action: 'Select all',
      },
      selected: {
        status: (a: LibrarySelectionSelectedStatusArgs) => `${a.count} selected`,
      },
      toolbar: {
        label: 'Selected songs',
      },
    },
    shuffle: {
      action: 'Shuffle',
    },
    sort: {
      alphabetical: {
        title: 'A–Z',
      },
      field: {
        title: 'Sort by',
      },
      recent: {
        title: 'Recent',
      },
      year: {
        title: 'Year',
      },
    },
    track: {
      addToPlaylist: {
        label: (a: LibraryTrackAddToPlaylistLabelArgs) => `Add ${a.title} to a playlist`,
      },
      delete: {
        confirm: (a: LibraryTrackDeleteConfirmArgs) =>
          `Delete ${a.track} from your library? This cannot be undone.`,
        label: (a: LibraryTrackDeleteLabelArgs) => `Delete ${a.title}`,
        title: 'Delete song',
      },
      failed: {
        status: 'Download failed',
      },
      pending: {
        status: 'Downloading…',
      },
      play: {
        action: 'Play',
        label: (a: LibraryTrackPlayLabelArgs) => `Play ${a.title}`,
      },
      playNext: {
        label: (a: LibraryTrackPlayNextLabelArgs) => `Play ${a.title} next`,
      },
      queue: {
        label: (a: LibraryTrackQueueLabelArgs) => `Add ${a.title} to the queue`,
      },
      ready: {
        status: 'In library',
      },
      retry: {
        action: 'Retry download',
        label: (a: LibraryTrackRetryLabelArgs) => `Retry downloading ${a.title}`,
      },
      retrying: {
        status: 'Retrying…',
      },
      select: {
        label: (a: LibraryTrackSelectLabelArgs) => `Select ${a.title}`,
      },
    },
    tracks: {
      count: (a: LibraryTracksCountArgs) =>
        a.count === 1 ? `${a.count} song` : `${a.count} songs`,
      empty: 'No songs yet. Search for music and save it.',
      loading: {
        status: 'Loading your songs…',
      },
      noMatch: {
        empty: 'No songs match.',
      },
    },
  },
  playback: {
    lyrics: {
      back: {
        action: 'Back to player',
      },
      credits: {
        writers: {
          body: (a: PlaybackLyricsCreditsWritersBodyArgs) => `Written by ${a.writers}`,
        },
      },
      instrumental: {
        label: 'Instrumental',
      },
      line: {
        seek: {
          title: 'Seek to this line',
        },
      },
      loading: {
        label: 'Loading lyrics',
      },
      title: 'Lyrics',
      unavailable: {
        empty: 'No lyrics for this song.',
      },
    },
    mini: {
      open: {
        label: (a: PlaybackMiniOpenLabelArgs) => `Open now playing: ${a.title}`,
      },
    },
    nowPlaying: {
      close: {
        action: 'Close',
      },
      title: 'Now playing',
    },
    options: {
      title: 'Player options',
    },
    player: {
      label: 'Player',
    },
    preview: {
      title: 'Preview',
    },
    progress: {
      label: 'Song progress',
    },
    queue: {
      earlier: {
        action: 'Up',
        label: (a: PlaybackQueueEarlierLabelArgs) => `Move ${a.title} up`,
      },
      empty: 'Nothing is queued after this song.',
      later: {
        action: 'Down',
        label: (a: PlaybackQueueLaterLabelArgs) => `Move ${a.title} down`,
      },
      play: {
        label: (a: PlaybackQueuePlayLabelArgs) => `Play ${a.title} now`,
      },
      remove: {
        action: 'Remove',
        label: (a: PlaybackQueueRemoveLabelArgs) => `Remove ${a.title} from the queue`,
      },
      title: 'Queue',
      upNext: {
        title: 'Up next',
      },
    },
    rate: {
      title: 'Playback speed',
    },
    repeatMode: {
      action: 'Repeat',
      all: {
        action: 'Repeat: all songs',
      },
      off: {
        action: 'Repeat: off',
      },
      one: {
        action: 'Repeat: this song',
      },
    },
    scrubber: {
      progress: {
        label: (a: PlaybackScrubberProgressLabelArgs) => `${a.position} of ${a.duration}`,
      },
      seek: {
        label: 'Seek',
      },
    },
    shortcuts: {
      back: {
        body: 'Back 10 seconds',
        keys: {
          title: 'J or Left',
        },
      },
      forward: {
        body: 'Forward 10 seconds',
        keys: {
          title: 'L or Right',
        },
      },
      off: {
        body: 'Keyboard shortcuts are off. Turn them on in Settings.',
      },
      playPause: {
        body: 'Play or pause',
        keys: {
          title: 'Space or K',
        },
      },
      title: 'Keyboard shortcuts',
    },
    shuffle: {
      action: 'Shuffle',
    },
    sleep: {
      duration: {
        title: (a: PlaybackSleepDurationTitleArgs) => `${a.minutes} minutes`,
      },
      left: {
        status: (a: PlaybackSleepLeftStatusArgs) => `${a.minutes} min left`,
      },
      off: {
        action: 'Off',
      },
      pausing: {
        status: (a: PlaybackSleepPausingStatusArgs) => `Pausing in ${a.minutes} min`,
      },
      title: 'Sleep timer',
    },
    track: {
      unknownArtist: {
        title: 'Unknown artist',
      },
    },
    transport: {
      next: {
        action: 'Next',
      },
      nextTrack: {
        action: 'Next song',
      },
      pause: {
        action: 'Pause',
      },
      play: {
        action: 'Play',
      },
      previous: {
        action: 'Previous',
      },
      previousTrack: {
        action: 'Previous song',
      },
    },
    volume: {
      title: 'Volume',
    },
  },
  search: {
    album: {
      playAll: {
        action: (a: SearchAlbumPlayAllActionArgs) => `Play ${a.count}`,
      },
      released: {
        body: (a: SearchAlbumReleasedBodyArgs) => `Released ${a.year}`,
      },
      saveAll: {
        action: (a: SearchAlbumSaveAllActionArgs) => `Save ${a.count}`,
        label: (a: SearchAlbumSaveAllLabelArgs) =>
          a.count === 1
            ? `Save ${a.count} song to your library`
            : `Save ${a.count} songs to your library`,
      },
      saveToPlay: {
        body: 'Save songs to your library to play them here.',
      },
      saved: {
        status: (a: SearchAlbumSavedStatusArgs) => `Saved ${a.count} to your library.`,
      },
      tracks: {
        empty: 'No songs found for this album.',
      },
    },
    artist: {
      albums: {
        empty: 'No albums found.',
      },
      topTracks: {
        empty: 'No top songs found.',
        title: 'Top songs',
      },
    },
    checkAgain: {
      action: 'Check again',
    },
    detail: {
      back: {
        action: 'Back to search',
      },
      missing: {
        action: 'Search for it again',
        title: "We couldn't find that",
      },
    },
    discover: {
      title: 'Discover',
    },
    fact: {
      album: {
        title: 'Album',
      },
      genre: {
        title: 'Genre',
      },
      length: {
        title: 'Length',
      },
      year: {
        title: 'Year',
      },
    },
    favorite: {
      add: {
        action: 'Favourite',
        label: (a: SearchFavoriteAddLabelArgs) => `Add ${a.title} to favourites`,
      },
      added: {
        status: 'Favourited',
      },
      remove: {
        label: (a: SearchFavoriteRemoveLabelArgs) => `Remove ${a.title} from favourites`,
      },
    },
    filter: {
      all: {
        title: 'All',
      },
    },
    filters: {
      label: 'Filter results',
    },
    hit: {
      preview: {
        action: 'Preview',
        label: (a: SearchHitPreviewLabelArgs) => `Play a preview of ${a.title}`,
      },
    },
    kind: {
      album: {
        title: 'Album',
      },
      artist: {
        title: 'Artist',
      },
      other: {
        title: 'Result',
      },
      track: {
        title: 'Song',
      },
    },
    library: {
      count: (a: SearchLibraryCountArgs) =>
        a.count === 1 ? `${a.count} song in your library` : `${a.count} songs in your library`,
      empty: 'Nothing from here is in your library yet.',
      loading: {
        status: 'Loading your library…',
      },
      title: 'In your library',
    },
    list: {
      pending: {
        status: 'Still loading, check back in a moment.',
      },
    },
    loadMore: {
      loading: {
        status: 'Loading more…',
      },
      retry: {
        action: 'Try loading more again',
      },
    },
    owned: {
      count: {
        body: (a: SearchOwnedCountBodyArgs) => `${a.count} in your library`,
      },
      partial: {
        body: (a: SearchOwnedPartialBodyArgs) => `${a.owned} of ${a.total} in your library`,
      },
    },
    ownership: {
      add: {
        status: 'Not in your library yet. Save it to download it.',
      },
      ready: {
        status: 'In your library.',
      },
      saving: {
        status: 'Downloading to your library…',
      },
    },
    query: {
      clear: {
        action: 'Clear',
      },
      field: {
        label: 'Search for songs, albums and artists',
      },
      placeholder: 'Search songs, albums, artists',
    },
    recent: {
      clear: {
        action: 'Clear history',
      },
      clearing: {
        status: 'Clearing…',
      },
      empty:
        'Nothing searched yet. Type at least two characters to find songs, albums and artists.',
      loading: {
        status: 'Loading recent searches…',
      },
      title: 'Recent searches',
    },
    results: {
      albums: {
        empty: 'No albums found.',
        seeAll: {
          label: 'See all albums',
        },
      },
      artists: {
        empty: 'No artists found.',
        seeAll: {
          label: 'See all artists',
        },
      },
      corrected: {
        status: (a: SearchResultsCorrectedStatusArgs) => `Showing results for “${a.query}”.`,
      },
      count: (a: SearchResultsCountArgs) =>
        a.count === 1 ? `${a.count} result` : `${a.count} results`,
      loading: {
        status: 'Searching…',
      },
      more: {
        title: 'More results',
      },
      noMatch: {
        empty: (a: SearchResultsNoMatchEmptyArgs) =>
          `No matches for “${a.query}”. Check the spelling or try fewer words.`,
      },
      none: {
        status: 'No matches',
      },
      original: {
        action: (a: SearchResultsOriginalActionArgs) => `Search instead for “${a.query}”`,
      },
      partial: {
        count: (a: SearchResultsPartialCountArgs) =>
          a.count === 1
            ? `${a.count} result. Some results may be missing`
            : `${a.count} results. Some results may be missing`,
      },
      top: {
        title: 'Top result',
      },
      tracks: {
        empty: 'No songs found.',
        seeAll: {
          label: 'See all songs',
        },
      },
    },
    save: {
      add: {
        action: 'Save',
        label: (a: SearchSaveAddLabelArgs) => `Save ${a.title} to your library`,
      },
      retry: {
        action: 'Retry',
        label: (a: SearchSaveRetryLabelArgs) => `Retry saving ${a.title}`,
      },
      saved: {
        label: (a: SearchSaveSavedLabelArgs) => `${a.title} is in your library`,
        status: 'Saved',
      },
      saving: {
        label: (a: SearchSaveSavingLabelArgs) => `${a.title} is downloading`,
        status: 'Saving…',
      },
    },
    screen: {
      title: 'Search',
    },
    seeAll: {
      action: 'See all',
    },
    suggestion: {
      query: {
        title: 'Search',
      },
    },
    suggestions: {
      label: 'Suggestions',
    },
    topMatch: {
      noMatch: {
        empty: (a: SearchTopMatchNoMatchEmptyArgs) => `Nothing found for ${a.name}.`,
      },
    },
    track: {
      featuring: {
        label: (a: SearchTrackFeaturingLabelArgs) => `Songs featuring ${a.name}`,
      },
      related: {
        empty: 'No related songs found.',
        title: 'Related songs',
      },
    },
    unreleased: {
      back: {
        action: (a: SearchUnreleasedBackActionArgs) => `Back to ${a.name}`,
      },
      checking: {
        status: 'Checking for unreleased songs…',
      },
      empty: 'No unreleased songs found.',
      genius: {
        action: (a: SearchUnreleasedGeniusActionArgs) => `Open ${a.title} on Genius`,
      },
      list: {
        empty: 'No playable songs for this artist.',
        finding: {
          status: 'Still finding more…',
        },
        loading: {
          status: 'Loading unreleased songs…',
        },
        noMatch: {
          empty: (a: SearchUnreleasedListNoMatchEmptyArgs) => `No matches for “${a.query}”.`,
        },
        slow: {
          status: 'This is taking longer than usual.',
        },
      },
      looking: {
        status: 'Looking for unreleased songs…',
      },
      noAudio: {
        status: 'no audio found',
      },
      offStreaming: {
        status: 'Not on streaming services',
      },
      open: {
        label: (a: SearchUnreleasedOpenLabelArgs) => `Open ${a.title} on ${a.host}`,
      },
      openWeb: {
        label: (a: SearchUnreleasedOpenWebLabelArgs) => `Open ${a.title} on the web`,
      },
      screen: {
        title: 'Not on streaming',
      },
      search: {
        title: 'Search these songs',
      },
      seeAll: {
        label: 'See all unreleased',
      },
      seeAllCount: {
        action: (a: SearchUnreleasedSeeAllCountActionArgs) => `See all (${a.count})`,
      },
      stillChecking: {
        status: 'Still checking for unreleased songs. Check back in a moment.',
      },
      title: 'Unreleased',
    },
    versions: {
      close: {
        action: 'Close',
      },
      count: (a: SearchVersionsCountArgs) =>
        a.count === 1 ? `${a.count} version` : `${a.count} versions`,
      list: {
        label: (a: SearchVersionsListLabelArgs) => `Versions of ${a.title}`,
      },
      show: {
        label: (a: SearchVersionsShowLabelArgs) =>
          a.count === 1
            ? `Show ${a.count} version of ${a.title}`
            : `Show ${a.count} versions of ${a.title}`,
      },
    },
    wrongAlbum: {
      action: 'Wrong album?',
      thanks: {
        status: 'Thanks, noted',
      },
    },
  },
  settings: {
    account: {
      signedOut: {
        body: 'Not signed in',
      },
      title: 'Account',
    },
    clearHistory: {
      action: 'Clear search history',
      confirm: {
        action: 'Clear',
        body: 'Your recent searches will be deleted from this device and the server.',
        title: 'Clear search history?',
      },
    },
    danger: {
      title: 'Danger zone',
    },
    featured: {
      action: 'Resolve featured artists',
      body: 'Looks through your library for songs that credit featured artists and links them up.',
      running: {
        status: 'Resolving…',
      },
    },
    keyboard: {
      shortcuts: {
        body: 'Single keys such as K, N, P, J, L, S, R, Q and the space bar control the player. Turn them off if they get in the way of speech input or a screen reader. Saved on this browser only.',
        title: 'Player keyboard shortcuts',
      },
      title: 'Keyboard',
    },
    library: {
      title: 'Library',
    },
    screen: {
      title: 'Settings',
    },
    theme: {
      browser: {
        body: 'Saved on this browser only.',
      },
      dark: {
        title: 'Dark',
      },
      light: {
        title: 'Light',
      },
      match: {
        title: 'Match my device',
      },
      title: 'Theme',
    },
  },
} as const;
