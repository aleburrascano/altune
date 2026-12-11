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

interface LibraryFeaturingDocumentTitleArgs {
  readonly title: string;
}

interface LibraryFeaturingEmptyArgs {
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
    featuring: {
      document: {
        title: (a: LibraryFeaturingDocumentTitleArgs) => `Featuring ${a.title} · Altune`,
      },
      empty: (a: LibraryFeaturingEmptyArgs) => `Nothing in your library featuring ${a.name} yet.`,
      loading: {
        status: 'Loading songs…',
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
} as const;
