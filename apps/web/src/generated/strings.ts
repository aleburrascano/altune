interface AccountAuthWeakPasswordFailedArgs {
  readonly requirements: string;
}

interface AccountLinkDeclinedFailedArgs {
  readonly description: string;
}

interface AccountWeakPasswordUnknownBodyArgs {
  readonly code: string;
}

interface DownloadBarAllFailedTitleArgs {
  readonly count: number;
}

interface DownloadBarAndFailedTitleArgs {
  readonly summary: string;
  readonly count: number;
}

interface DownloadBarAtLeastTitleArgs {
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

interface DownloadDismissLabelArgs {
  readonly title: string;
}

interface DownloadListMoreStatusArgs {
  readonly count: number;
}

interface DownloadRetryFailedArgs {
  readonly reason: string;
}

interface DownloadRetryLabelArgs {
  readonly title: string;
}

interface DownloadRetryNamedFailedArgs {
  readonly title: string;
  readonly reason: string;
}

interface DownloadRetryWaitCoolingDownFailedArgs {
  readonly wait: string;
}

interface DownloadRetryWaitMinutesCountArgs {
  readonly count: number;
}

interface DownloadRetryWaitRateLimitedFailedArgs {
  readonly wait: string;
}

interface DownloadRetryWaitSecondsCountArgs {
  readonly count: number;
}

interface FavoritesCountLabelArgs {
  readonly count: number;
}

interface FavoritesLoadFailedArgs {
  readonly reason: string;
}

interface FavoritesRemoveItemFailedArgs {
  readonly title: string;
  readonly reason: string;
}

interface FavoritesRemoveLabelArgs {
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

interface LibraryAddToPlaylistFailedArgs {
  readonly reason: string;
}

interface LibraryAddToPlaylistNotAddedFailedArgs {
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

interface LibraryAlbumsFailedArgs {
  readonly reason: string;
}

interface LibraryArtistsFailedArgs {
  readonly reason: string;
}

interface LibraryDocumentTitleArgs {
  readonly title: string;
}

interface LibraryFeaturedArtistsPartialStatusArgs {
  readonly updated: number;
  readonly scanned: number;
  readonly failed: number;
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

interface LibraryFeaturingFailedArgs {
  readonly reason: string;
}

interface LibraryNameTooLongFailedArgs {
  readonly limit: number;
}

interface LibraryPlayAllPartialFailedArgs {
  readonly count: number;
}

interface LibraryPlaylistCreatedBodyArgs {
  readonly date: string;
}

interface LibraryPlaylistDeleteConfirmArgs {
  readonly name: string;
}

interface LibraryPlaylistDeleteFailedArgs {
  readonly reason: string;
}

interface LibraryPlaylistLoadFailedArgs {
  readonly reason: string;
}

interface LibraryPlaylistMenuLabelArgs {
  readonly name: string;
}

interface LibraryPlaylistNewFailedArgs {
  readonly reason: string;
}

interface LibraryPlaylistRemoveTrackConfirmArgs {
  readonly track: string;
  readonly playlist: string;
}

interface LibraryPlaylistRemoveTrackDoneStatusArgs {
  readonly count: number;
  readonly playlist: string;
}

interface LibraryPlaylistRemoveTrackFailedArgs {
  readonly reason: string;
}

interface LibraryPlaylistRenameFailedArgs {
  readonly reason: string;
}

interface LibraryPlaylistReorderFailedArgs {
  readonly name: string;
  readonly reason: string;
}

interface LibraryPlaylistSummaryBodyArgs {
  readonly tracks: string;
  readonly minutes: number;
}

interface LibraryPlaylistUpdatedBodyArgs {
  readonly date: string;
}

interface LibraryPlaylistsCountArgs {
  readonly count: number;
}

interface LibraryPlaylistsFailedArgs {
  readonly reason: string;
}

interface LibrarySearchShortBodyArgs {
  readonly count: number;
}

interface LibrarySelectionDeleteConfirmArgs {
  readonly count: number;
}

interface LibrarySelectionDeleteFailedArgs {
  readonly count: number;
  readonly reason: string;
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

interface LibraryTrackDeleteFailedArgs {
  readonly reason: string;
}

interface LibraryTrackDetailsBitrateBodyArgs {
  readonly kbps: number;
}

interface LibraryTrackDetailsFailedArgs {
  readonly reason: string;
}

interface LibraryTrackDetailsLengthBodyArgs {
  readonly measured: string;
  readonly expected: string;
}

interface LibraryTrackFeaturedLabelArgs {
  readonly name: string;
}

interface LibraryTrackMoreLabelArgs {
  readonly title: string;
}

interface LibraryTrackNumberNamedFailedArgs {
  readonly title: string;
  readonly reason: string;
}

interface LibraryTrackPlayLabelArgs {
  readonly title: string;
}

interface LibraryTrackReacquireNamedFailedArgs {
  readonly title: string;
  readonly reason: string;
}

interface LibraryTrackSelectLabelArgs {
  readonly title: string;
}

interface LibraryTracksCountArgs {
  readonly count: number;
}

interface LibraryTracksFailedArgs {
  readonly reason: string;
}

interface PlaybackLyricsCreditsWritersBodyArgs {
  readonly writers: string;
}

interface PlaybackPlayFailedArgs {
  readonly reason: string;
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

interface PlaybackSourcePlaylistLabelArgs {
  readonly name: string;
}

interface SearchAlbumDiscTitleArgs {
  readonly number: number;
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

interface SearchAlbumSaveAllFailedArgs {
  readonly saved: number;
  readonly failed: number;
}

interface SearchAlbumSaveAllLabelArgs {
  readonly count: number;
}

interface SearchAlbumSavedStatusArgs {
  readonly count: number;
}

interface SearchCollapsedCountBodyArgs {
  readonly count: number;
}

interface SearchFavoriteAddLabelArgs {
  readonly title: string;
}

interface SearchFavoriteItemFailedArgs {
  readonly title: string;
  readonly reason: string;
}

interface SearchFavoriteRemoveFailedArgs {
  readonly title: string;
  readonly reason: string;
}

interface SearchFavoriteRemoveLabelArgs {
  readonly title: string;
}

interface SearchFeaturingLineBodyArgs {
  readonly artist: string;
  readonly guests: string;
}

interface SearchHitPreviewLabelArgs {
  readonly title: string;
}

interface SearchLibraryCountArgs {
  readonly count: number;
}

interface SearchLibraryPartialStatusArgs {
  readonly shown: number;
  readonly total: number;
}

interface SearchListProviderStatusArgs {
  readonly provider: string;
}

interface SearchLoadFailedArgs {
  readonly reason: string;
}

interface SearchNamesMoreBodyArgs {
  readonly names: string;
  readonly name: string;
}

interface SearchOwnedCountBodyArgs {
  readonly count: number;
}

interface SearchOwnedPartialBodyArgs {
  readonly owned: number;
  readonly total: number;
}

interface SearchProviderCircuitOpenFailedArgs {
  readonly provider: string;
}

interface SearchProviderErrorFailedArgs {
  readonly provider: string;
}

interface SearchProviderPendingStatusArgs {
  readonly provider: string;
}

interface SearchProviderRateLimitedFailedArgs {
  readonly provider: string;
}

interface SearchProviderTimeoutFailedArgs {
  readonly provider: string;
}

interface SearchProviderUnknownFailedArgs {
  readonly provider: string;
}

interface SearchQueryShortBodyArgs {
  readonly count: number;
}

interface SearchRatingUnvotedBodyArgs {
  readonly rating: string;
}

interface SearchRatingValueBodyArgs {
  readonly rating: string;
  readonly count: number;
}

interface SearchRecentClearFailedArgs {
  readonly reason: string;
}

interface SearchRelatedAlbumTracksTitleArgs {
  readonly name: string;
}

interface SearchRelatedArtistAlbumsTitleArgs {
  readonly name: string;
}

interface SearchRelatedLibraryMatchesTitleArgs {
  readonly name: string;
}

interface SearchRelatedOtherTitleArgs {
  readonly name: string;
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

interface SearchResultsSearchFailedArgs {
  readonly reason: string;
}

interface SearchSaveAddLabelArgs {
  readonly title: string;
}

interface SearchSaveItemFailedArgs {
  readonly title: string;
  readonly reason: string;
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

interface SearchSourceOpenActionArgs {
  readonly provider: string;
}

interface SearchTopMatchFailedArgs {
  readonly name: string;
  readonly reason: string;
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

interface SearchUnreleasedCountArgs {
  readonly count: number;
}

interface SearchUnreleasedGeniusActionArgs {
  readonly title: string;
}

interface SearchUnreleasedListFailedArgs {
  readonly reason: string;
}

interface SearchUnreleasedListNoMatchEmptyArgs {
  readonly query: string;
}

interface SearchUnreleasedLoadFailedArgs {
  readonly reason: string;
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

interface SearchVersionsListenActionArgs {
  readonly provider: string;
}

interface SearchVersionsOpenActionArgs {
  readonly host: string;
}

interface SearchVersionsShowLabelArgs {
  readonly count: number;
  readonly title: string;
}

interface SearchWrongAlbumFailedArgs {
  readonly reason: string;
}

interface SettingsClearHistoryFailedArgs {
  readonly reason: string;
}

interface SettingsFeaturedFailedArgs {
  readonly reason: string;
}

export const strings = {
  account: {
    auth: {
      emailNotConfirmed: {
        failed:
          'Confirm your email first. Check your inbox for the confirmation link, then sign in.',
      },
      invalidCredentials: {
        failed: 'Email or password is incorrect.',
      },
      network: {
        failed: "Can't reach the server. Check your connection and try again.",
      },
      signUpClosed: {
        failed: 'Sign-ups are closed right now.',
      },
      tooManyAttempts: {
        failed: 'Too many attempts. Wait a moment and try again.',
      },
      weakPassword: {
        failed: (a: AccountAuthWeakPasswordFailedArgs) =>
          `Choose a stronger password. ${a.requirements}`,
      },
    },
    backToSignIn: {
      action: 'Back to sign in',
    },
    brand: {
      claim: {
        title: 'Your music, in a library you own.',
      },
      label: 'About Altune',
      pitch: {
        body: 'Find songs across providers, save them to your own server, and stream them anywhere.',
      },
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
      mismatch: {
        failed: "Passwords don't match.",
      },
      title: 'Confirm password',
    },
    divider: {
      body: 'or',
    },
    emailField: {
      invalid: {
        failed: 'Enter a valid email address.',
      },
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
      body: 'Open the reset link from your email on this device, or request a new one.',
      title: "This link isn't valid",
    },
    link: {
      declined: {
        failed: (a: AccountLinkDeclinedFailedArgs) => `The sign-in was refused: ${a.description}`,
      },
      expired: {
        failed: 'This link has expired. Request a new one from the sign-in screen.',
      },
      refused: {
        failed:
          'It may have expired or already been used. Request a new one from the sign-in screen.',
      },
      unreachable: {
        failed: 'We could not reach the server. Check your connection and open the link again.',
      },
    },
    linkFailed: {
      title: "This link didn't work",
    },
    newPassword: {
      action: 'Update password',
      failed: "Couldn't update your password. Please try again.",
      pending: {
        status: 'Updating…',
      },
      revokeOthers: {
        failed: "We couldn't sign out your other devices. They may still be signed in.",
      },
      title: 'Choose a new password',
    },
    newPasswordField: {
      title: 'New password',
      weak: {
        failed: "That password doesn't meet the requirements.",
      },
    },
    oauth: {
      failed: "Couldn't sign in with that provider. Please try again.",
    },
    oauthLink: {
      status: 'Signing you in…',
    },
    otherWays: {
      label: 'Other ways to sign in',
    },
    passwordField: {
      missing: {
        failed: 'Enter your password.',
      },
      title: 'Password',
    },
    passwordRequirements: {
      body: 'Use 8+ characters with upper- and lowercase letters, a number, and a symbol.',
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
      failed: "Couldn't send the reset email. Please try again.",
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
      failed: "Couldn't sign you in. Please try again.",
      pending: {
        status: 'Signing in…',
      },
      prompt: {
        body: 'No account?',
      },
      title: 'Sign in',
      weakPassword: {
        action: 'Change password',
        body: 'It signed you in, but it is easy to guess. Choose a stronger one.',
        title: 'Your password is weak',
      },
    },
    signOut: {
      action: 'Sign out',
      confirm: 'Sign out of Altune?',
      dialog: {
        label: 'Confirm sign out',
      },
      failed: "Couldn't sign you out. Try again.",
      pending: {
        status: 'Signing out…',
      },
    },
    signUp: {
      action: 'Sign up',
      failed: "Couldn't create your account. Please try again.",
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
    weakPassword: {
      characters: {
        body: 'It is missing a kind of character the server requires.',
      },
      length: {
        body: 'It is too short.',
      },
      title: 'Choose a stronger password.',
      unknown: {
        body: (a: AccountWeakPasswordUnknownBodyArgs) =>
          `It does not meet a requirement (code: ${a.code}).`,
      },
    },
  },
  app: {
    account: {
      menu: {
        label: 'Account',
      },
    },
    boundary: {
      body: 'The page hit a problem. Your changes on the server are safe.',
      title: 'Something went wrong',
    },
    frame: {
      brand: {
        title: 'Altune',
      },
      nav: {
        label: 'Main',
      },
      sections: {
        label: 'Sections',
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
      atLeast: {
        title: (a: DownloadBarAtLeastTitleArgs) => `Downloading ${a.count}+ songs`,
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
    card: {
      seeAll: {
        action: 'See all',
      },
    },
    dismiss: {
      action: 'Dismiss',
      label: (a: DownloadDismissLabelArgs) => `Dismiss ${a.title}`,
      untitled: {
        label: 'Dismiss this song',
      },
    },
    entry: {
      untitled: {
        title: 'Song',
      },
    },
    failure: {
      cancelled: {
        status: 'The download was cancelled. Try again to get it.',
      },
      downloadFailed: {
        status: 'The download failed. Try again.',
      },
      generic: {
        status: "Couldn't get this song. Try again.",
      },
      noMatch: {
        status: "Couldn't find this song. Try another version of it.",
      },
      refused: {
        status: 'Too busy to get this song. Try again.',
      },
      replace: {
        status: "Couldn't replace the audio. The old audio still plays.",
      },
      sourceUnavailable: {
        status: "Couldn't reach the music service. Try again.",
      },
      storageFailed: {
        status: "Couldn't save this song. Try again.",
      },
    },
    list: {
      clearFailed: {
        action: 'Clear failed',
      },
      close: {
        action: 'Close',
      },
      more: {
        status: (a: DownloadListMoreStatusArgs) =>
          a.count === 1
            ? `Showing ${a.count} download. The rest appear as it finishes.`
            : `Showing ${a.count} downloads. The rest appear as these finish.`,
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
      alreadyRunning: {
        failed: 'This song is already downloading. You can follow it in your downloads.',
      },
      coolingDown: {
        failed: 'This song was tried a moment ago. Wait a little, then retry.',
      },
      failed: (a: DownloadRetryFailedArgs) => `Couldn't retry the download. ${a.reason} Try again.`,
      gone: {
        failed: 'This song is no longer in your library. Save it again to get it.',
      },
      label: (a: DownloadRetryLabelArgs) => `Retry downloading ${a.title}`,
      named: {
        failed: (a: DownloadRetryNamedFailedArgs) => `${a.title}: ${a.reason}`,
      },
      notFailed: {
        failed: 'This song is no longer marked as failed, so there is nothing to retry.',
      },
      offline: {
        failed:
          'You seem to be offline, so the retry may not have been sent. Check the connection, then retry.',
      },
      paused: {
        failed: 'Downloads are paused right now. Retry later.',
      },
      pending: {
        status: 'Retrying…',
      },
      rateLimited: {
        failed: 'Too many retries just now. Wait a moment, then retry.',
      },
      server: {
        failed: 'Something went wrong on our side. Retry in a moment.',
      },
      signedOut: {
        failed: 'Your session has ended. Sign in again, then retry.',
      },
      timeout: {
        failed:
          'That took too long, so the retry may or may not have started. Check your downloads before you retry again.',
      },
      unavailable: {
        failed: 'The service is unavailable right now. Retry in a moment.',
      },
      untitled: {
        label: 'Retry downloading this song',
      },
      wait: {
        coolingDown: {
          failed: (a: DownloadRetryWaitCoolingDownFailedArgs) =>
            `This song was tried a moment ago. Retry in ${a.wait}.`,
        },
        minutes: {
          count: (a: DownloadRetryWaitMinutesCountArgs) =>
            a.count === 1 ? `${a.count} minute` : `${a.count} minutes`,
        },
        rateLimited: {
          failed: (a: DownloadRetryWaitRateLimitedFailedArgs) =>
            `Too many retries just now. Retry in ${a.wait}.`,
        },
        seconds: {
          count: (a: DownloadRetryWaitSecondsCountArgs) =>
            a.count === 1 ? `${a.count} second` : `${a.count} seconds`,
        },
      },
      waitOver: {
        coolingDown: {
          status: 'This song was tried a moment ago. You can retry now.',
        },
        label: 'You can retry now.',
        rateLimited: {
          status: 'There were too many retries. You can retry now.',
        },
      },
    },
  },
  error: {
    kind: {
      notAllowed: {
        body: 'That is not allowed right now.',
      },
      notFound: {
        body: 'It could not be found.',
      },
      offline: {
        body: 'You seem to be offline.',
      },
      rateLimited: {
        body: 'Too many requests. Wait a moment.',
      },
      server: {
        body: 'The server had a problem.',
      },
      timeout: {
        body: 'The server took too long to answer.',
      },
      unauthorized: {
        body: 'Your session has ended. Sign in again.',
      },
      unknown: {
        body: 'Something went wrong.',
      },
    },
  },
  favorites: {
    count: {
      label: (a: FavoritesCountLabelArgs) =>
        a.count === 1 ? `${a.count} favourite` : `${a.count} favourites`,
    },
    empty: {
      body: 'Tap the heart on an artist, album or song to keep it here.',
      title: 'No favourites yet',
    },
    group: {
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
    load: {
      failed: (a: FavoritesLoadFailedArgs) =>
        `Couldn't load your favourites. ${a.reason} Try again.`,
    },
    loading: {
      status: 'Loading favourites…',
    },
    remove: {
      item: {
        failed: (a: FavoritesRemoveItemFailedArgs) =>
          `Couldn't remove ${a.title} from your favourites. ${a.reason} Try again.`,
      },
      label: (a: FavoritesRemoveLabelArgs) => `Remove ${a.title} from favourites`,
    },
    screen: {
      title: 'Favourites',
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
      failed: (a: LibraryAddToPlaylistFailedArgs) =>
        `Couldn't add to the playlist. ${a.reason} Try again.`,
      loading: {
        status: 'Loading your playlists…',
      },
      notAdded: {
        failed: (a: LibraryAddToPlaylistNotAddedFailedArgs) =>
          `Created ${a.name}, but the songs could not be added. Add them from the playlist.`,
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
      failed: (a: LibraryAlbumsFailedArgs) => `Couldn't load your albums. ${a.reason} Try again.`,
      loading: {
        status: 'Loading your albums…',
      },
      noMatch: {
        empty: 'No albums match.',
      },
      none: {
        body: 'Save an album to see it here.',
        title: 'No albums yet',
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
      failed: (a: LibraryArtistsFailedArgs) => `Couldn't load your artists. ${a.reason} Try again.`,
      loading: {
        status: 'Loading your artists…',
      },
      noMatch: {
        empty: 'No artists match.',
      },
      none: {
        body: 'Save a song to see its artist here.',
        title: 'No artists yet',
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
      partial: {
        status: (a: LibraryFeaturedArtistsPartialStatusArgs) =>
          `Updated ${a.updated} of ${a.scanned} songs. ${a.failed} could not be resolved.`,
      },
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
      failed: (a: LibraryFeaturingFailedArgs) => `Couldn't load songs. ${a.reason} Try again.`,
      incomplete: {
        failed: 'This link is incomplete, so there is no artist to show.',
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
    find: {
      action: 'Find music',
    },
    group: {
      unknown: {
        failed: "We couldn't tell which one to show.",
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
      missing: {
        failed: 'Give the playlist a name.',
      },
      same: {
        failed: 'That is already its name.',
      },
      saving: {
        status: 'Saving…',
      },
      tooLong: {
        failed: (a: LibraryNameTooLongFailedArgs) =>
          `Use a shorter name, up to ${a.limit} bytes. Plain letters count as 1; accented, non-Latin and emoji characters count as 2 to 4.`,
      },
    },
    playAll: {
      action: 'Play all',
      partial: {
        failed: (a: LibraryPlayAllPartialFailedArgs) =>
          a.count === 1
            ? `Couldn't load all the songs here, so only ${a.count} song loaded so far will play.`
            : `Couldn't load all the songs here, so only ${a.count} songs loaded so far will play.`,
      },
    },
    playlist: {
      addTracks: {
        action: 'Add songs',
      },
      created: {
        body: (a: LibraryPlaylistCreatedBodyArgs) => `Created ${a.date}`,
      },
      delete: {
        action: 'Delete playlist',
        confirm: (a: LibraryPlaylistDeleteConfirmArgs) =>
          `Delete ${a.name}? The songs stay in your library.`,
        failed: (a: LibraryPlaylistDeleteFailedArgs) =>
          `Couldn't delete the playlist. ${a.reason} Try again.`,
        title: 'Delete playlist',
      },
      empty: 'This playlist is empty. Add songs from your library.',
      gone: {
        failed: 'This playlist no longer exists.',
      },
      load: {
        failed: (a: LibraryPlaylistLoadFailedArgs) =>
          `Couldn't load the playlist. ${a.reason} Try again.`,
      },
      loading: {
        status: 'Loading the playlist…',
      },
      menu: {
        label: (a: LibraryPlaylistMenuLabelArgs) => `More actions for ${a.name}`,
      },
      moveDown: {
        action: 'Move down',
      },
      moveUp: {
        action: 'Move up',
      },
      new: {
        action: 'New playlist',
        failed: (a: LibraryPlaylistNewFailedArgs) =>
          `Couldn't create the playlist. ${a.reason} Try again.`,
        title: 'New playlist',
      },
      removeTrack: {
        action: 'Remove',
        confirm: (a: LibraryPlaylistRemoveTrackConfirmArgs) =>
          `Remove ${a.track} from ${a.playlist}?`,
        done: {
          status: (a: LibraryPlaylistRemoveTrackDoneStatusArgs) =>
            a.count === 1
              ? `Removed ${a.count} song from ${a.playlist}.`
              : `Removed ${a.count} songs from ${a.playlist}.`,
        },
        failed: (a: LibraryPlaylistRemoveTrackFailedArgs) =>
          `Couldn't remove the song. ${a.reason} Try again.`,
        title: 'Remove from playlist',
      },
      rename: {
        action: 'Rename',
        failed: (a: LibraryPlaylistRenameFailedArgs) =>
          `Couldn't rename the playlist. ${a.reason} Try again.`,
        title: 'Rename playlist',
      },
      reorder: {
        failed: (a: LibraryPlaylistReorderFailedArgs) =>
          `Couldn't reorder ${a.name}. ${a.reason} Try again.`,
      },
      screen: {
        label: 'Playlist',
      },
      summary: {
        body: (a: LibraryPlaylistSummaryBodyArgs) => `${a.tracks} · ${a.minutes} min`,
      },
      updated: {
        body: (a: LibraryPlaylistUpdatedBodyArgs) => `Updated ${a.date}`,
      },
    },
    playlists: {
      count: (a: LibraryPlaylistsCountArgs) =>
        a.count === 1 ? `${a.count} playlist` : `${a.count} playlists`,
      empty: 'No playlists yet. Make one with New playlist.',
      failed: (a: LibraryPlaylistsFailedArgs) =>
        `Couldn't load your playlists. ${a.reason} Try again.`,
      loading: {
        status: 'Loading your playlists…',
      },
      noMatch: {
        empty: 'No playlists match.',
      },
      none: {
        body: 'Make one with New playlist, then add songs from your library.',
        title: 'No playlists yet',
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
        failed: (a: LibrarySelectionDeleteFailedArgs) =>
          `Couldn't delete ${a.count} of the songs. ${a.reason} Try again.`,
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
    table: {
      actions: {
        title: 'Actions',
      },
      added: {
        title: 'Added',
      },
      album: {
        title: 'Album',
      },
      name: {
        title: 'Title',
      },
      selected: {
        title: 'Selected',
      },
      status: {
        title: 'Status',
      },
      time: {
        title: 'Time',
      },
      tracks: {
        label: 'Songs',
      },
    },
    track: {
      addToPlaylist: {
        label: (a: LibraryTrackAddToPlaylistLabelArgs) => `Add ${a.title} to a playlist`,
      },
      delete: {
        confirm: (a: LibraryTrackDeleteConfirmArgs) =>
          `Delete ${a.track} from your library? This cannot be undone.`,
        failed: (a: LibraryTrackDeleteFailedArgs) =>
          `Couldn't delete the song. ${a.reason} Try again.`,
        title: 'Delete song',
      },
      details: {
        action: 'Song details',
        added: {
          title: 'Added to your library',
        },
        album: {
          title: 'Album',
        },
        bitrate: {
          body: (a: LibraryTrackDetailsBitrateBodyArgs) => `${a.kbps} kbps`,
          title: 'Bitrate',
        },
        close: {
          action: 'Close',
        },
        codec: {
          title: 'Codec',
        },
        downloaded: {
          title: 'Downloaded',
        },
        failed: (a: LibraryTrackDetailsFailedArgs) =>
          `Couldn't load the file details. ${a.reason} Try again.`,
        failure: {
          title: 'Why the download failed',
        },
        genre: {
          title: 'Genre',
        },
        length: {
          body: (a: LibraryTrackDetailsLengthBodyArgs) => `${a.measured} (expected ${a.expected})`,
          title: 'Length',
        },
        loading: {
          status: 'Loading the file details…',
        },
        none: {
          empty: 'No file details are recorded for this song yet.',
        },
        size: {
          title: 'File size',
        },
        title: 'Song details',
      },
      failed: {
        status: 'Download failed',
      },
      featured: {
        label: (a: LibraryTrackFeaturedLabelArgs) => `Songs featuring ${a.name}`,
        title: 'feat.',
      },
      more: {
        label: (a: LibraryTrackMoreLabelArgs) => `More actions for ${a.title}`,
      },
      number: {
        action: 'Set track number',
        title: 'Track number',
      },
      numberNamed: {
        failed: (a: LibraryTrackNumberNamedFailedArgs) =>
          `Couldn't set the track number of ${a.title}. ${a.reason} Try again.`,
      },
      pending: {
        status: 'Downloading…',
      },
      play: {
        action: 'Play',
        label: (a: LibraryTrackPlayLabelArgs) => `Play ${a.title}`,
      },
      playing: {
        label: 'Playing',
      },
      reacquire: {
        action: 'Re-acquire audio',
        status: 'Re-acquiring…',
      },
      reacquireNamed: {
        failed: (a: LibraryTrackReacquireNamedFailedArgs) =>
          `Couldn't re-acquire ${a.title}. ${a.reason} Try again.`,
      },
      ready: {
        status: 'In library',
      },
      retry: {
        action: 'Retry download',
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
      failed: (a: LibraryTracksFailedArgs) => `Couldn't load your songs. ${a.reason} Try again.`,
      loading: {
        status: 'Loading your songs…',
      },
      noMatch: {
        empty: 'No songs match.',
      },
      none: {
        body: 'Search for music and save it. Saved songs download to your library and show up here.',
        title: 'No songs yet',
      },
    },
  },
  playback: {
    current: {
      unavailable: {
        status: "The song you were playing can't be played right now.",
      },
    },
    lyrics: {
      credits: {
        writers: {
          body: (a: PlaybackLyricsCreditsWritersBodyArgs) => `Written by ${a.writers}`,
        },
      },
      degraded: {
        status: 'The lyrics source had a problem, so these lyrics may be incomplete.',
      },
      instrumental: {
        label: 'Instrumental',
      },
      line: {
        seek: {
          title: 'Seek to this line',
        },
      },
      load: {
        failed: "Couldn't load lyrics.",
      },
      loading: {
        label: 'Loading lyrics',
      },
      title: 'Lyrics',
      unavailable: {
        empty: 'No lyrics for this song.',
      },
    },
    nowPlaying: {
      close: {
        action: 'Close',
        label: 'Close now playing',
      },
      title: 'Now playing',
    },
    options: {
      title: 'Player options',
    },
    play: {
      failed: (a: PlaybackPlayFailedArgs) => `Couldn't play this song. ${a.reason} Try again.`,
      unplayable: {
        failed: "This song can't be played in this browser.",
      },
    },
    player: {
      label: 'Player',
    },
    preview: {
      title: 'Preview',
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
    source: {
      library: {
        label: 'Playing from your library',
      },
      playlist: {
        label: (a: PlaybackSourcePlaylistLabelArgs) => `Playing from ${a.name}`,
      },
      unnamedPlaylist: {
        label: 'Playing from a playlist',
      },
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
      disc: {
        title: (a: SearchAlbumDiscTitleArgs) => `Disc ${a.number}`,
      },
      playAll: {
        action: (a: SearchAlbumPlayAllActionArgs) => `Play ${a.count}`,
      },
      released: {
        body: (a: SearchAlbumReleasedBodyArgs) => `Released ${a.year}`,
      },
      saveAll: {
        action: (a: SearchAlbumSaveAllActionArgs) => `Save ${a.count}`,
        failed: (a: SearchAlbumSaveAllFailedArgs) =>
          `Saved ${a.saved}, but ${a.failed} could not be saved. Try again.`,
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
      bio: {
        title: 'About',
      },
      compilations: {
        title: 'Compilations',
      },
      eps: {
        title: 'EPs',
      },
      live: {
        title: 'Live',
      },
      releases: {
        title: 'Albums',
      },
      similar: {
        title: 'Fans also like',
      },
      singleReleases: {
        title: 'Singles',
      },
      topTracks: {
        empty: 'No top songs found.',
        title: 'Top songs',
      },
    },
    checkAgain: {
      action: 'Check again',
    },
    collapsed: {
      count: {
        body: (a: SearchCollapsedCountBodyArgs) =>
          a.count === 1
            ? `and ${a.count} more with this name`
            : `and ${a.count} more with this name`,
      },
    },
    detail: {
      back: {
        action: 'Back to search',
      },
      loading: {
        status: 'Loading…',
      },
      missing: {
        action: 'Search for it again',
        failed:
          'This page was opened without enough to find it again, or it is no longer in the results.',
        title: "We couldn't find that",
      },
    },
    enrichment: {
      degraded: {
        status: 'Some details could not be loaded right now.',
      },
    },
    fact: {
      album: {
        title: 'Album',
      },
      area: {
        title: 'Area',
      },
      composer: {
        title: 'Composer',
      },
      copyright: {
        title: 'Copyright',
      },
      genre: {
        title: 'Genre',
      },
      genres: {
        title: 'Genres',
      },
      kind: {
        title: 'Type',
      },
      label: {
        title: 'Label',
      },
      length: {
        title: 'Length',
      },
      rating: {
        title: 'Rating',
      },
      releaseDate: {
        title: 'Release date',
      },
      views: {
        title: 'Views',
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
      item: {
        failed: (a: SearchFavoriteItemFailedArgs) =>
          `Couldn't favourite ${a.title}. ${a.reason} Try again.`,
      },
      remove: {
        failed: (a: SearchFavoriteRemoveFailedArgs) =>
          `Couldn't remove ${a.title} from favourites. ${a.reason} Try again.`,
        label: (a: SearchFavoriteRemoveLabelArgs) => `Remove ${a.title} from favourites`,
      },
      working: {
        status: 'Updating…',
      },
    },
    featuring: {
      line: {
        body: (a: SearchFeaturingLineBodyArgs) => `${a.artist} feat. ${a.guests}`,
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
      playlist: {
        title: 'Playlist',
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
      partial: {
        status: (a: SearchLibraryPartialStatusArgs) =>
          `Showing the first ${a.shown} of ${a.total} songs.`,
      },
      title: 'In your library',
    },
    list: {
      circuitOpen: {
        failed: 'The source is paused after repeated errors. Try again later.',
      },
      loading: {
        status: 'Loading…',
      },
      partial: {
        status: 'Some items may be missing.',
      },
      pending: {
        status: 'Still loading, check back in a moment.',
      },
      provider: {
        status: (a: SearchListProviderStatusArgs) => `From ${a.provider}`,
      },
      rateLimited: {
        failed: 'The source is busy right now. Try again in a moment.',
      },
      source: {
        failed: "Couldn't load this from its source right now. Try again.",
      },
      timeout: {
        failed: 'The source took too long to answer. Try again.',
      },
      unserved: {
        empty: 'This source has nothing for this one.',
      },
    },
    load: {
      failed: (a: SearchLoadFailedArgs) => `Couldn't load. ${a.reason} Try again.`,
    },
    loadMore: {
      loading: {
        status: 'Loading more…',
      },
      retry: {
        action: 'Try loading more again',
      },
    },
    mark: {
      explicit: {
        status: 'Explicit',
      },
      inLibrary: {
        status: 'In your library',
      },
      lyrics: {
        status: 'Lyrics',
      },
    },
    names: {
      more: {
        body: (a: SearchNamesMoreBodyArgs) => `${a.names}, ${a.name}`,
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
      download: {
        failed: 'The download failed. Press Retry to try again.',
      },
      ready: {
        status: 'In your library.',
      },
      saving: {
        status: 'Downloading to your library…',
      },
    },
    provider: {
      applemusic: {
        title: 'Apple Music',
      },
      circuitOpen: {
        failed: (a: SearchProviderCircuitOpenFailedArgs) =>
          `${a.provider} is paused after repeated errors.`,
      },
      coverartarchive: {
        title: 'Cover Art Archive',
      },
      deezer: {
        title: 'Deezer',
      },
      discogs: {
        title: 'Discogs',
      },
      error: {
        failed: (a: SearchProviderErrorFailedArgs) => `${a.provider} had an error.`,
      },
      fanart: {
        title: 'Fanart.tv',
      },
      genius: {
        title: 'Genius',
      },
      itunes: {
        title: 'iTunes',
      },
      musicbrainz: {
        title: 'MusicBrainz',
      },
      pending: {
        status: (a: SearchProviderPendingStatusArgs) => `${a.provider} is still loading.`,
      },
      rateLimited: {
        failed: (a: SearchProviderRateLimitedFailedArgs) => `${a.provider} is busy right now.`,
      },
      soundcloud: {
        title: 'SoundCloud',
      },
      spotify: {
        title: 'Spotify',
      },
      theaudiodb: {
        title: 'TheAudioDB',
      },
      timeout: {
        failed: (a: SearchProviderTimeoutFailedArgs) => `${a.provider} did not answer in time.`,
      },
      unknown: {
        failed: (a: SearchProviderUnknownFailedArgs) => `${a.provider} did not answer well.`,
      },
      wikidata: {
        title: 'Wikidata',
      },
      youtube: {
        title: 'YouTube',
      },
      ytmusic: {
        title: 'YouTube Music',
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
      short: {
        body: (a: SearchQueryShortBodyArgs) => `Type at least ${a.count} characters to search.`,
      },
    },
    rating: {
      unvoted: {
        body: (a: SearchRatingUnvotedBodyArgs) => `${a.rating} of 5`,
      },
      value: {
        body: (a: SearchRatingValueBodyArgs) =>
          a.count === 1
            ? `${a.rating} of 5, ${a.count} vote`
            : `${a.rating} of 5, ${a.count} votes`,
      },
    },
    recent: {
      clear: {
        action: 'Clear history',
        failed: (a: SearchRecentClearFailedArgs) =>
          `Couldn't clear history. ${a.reason} Try again.`,
      },
      clearing: {
        status: 'Clearing…',
      },
      empty:
        'Nothing searched yet. Type at least two characters to find songs, albums and artists.',
      failed: "Couldn't load your recent searches. Try again.",
      loading: {
        status: 'Loading recent searches…',
      },
      title: 'Recent searches',
    },
    related: {
      albumTracks: {
        title: (a: SearchRelatedAlbumTracksTitleArgs) => `Songs on ${a.name}`,
      },
      artistAlbums: {
        title: (a: SearchRelatedArtistAlbumsTitleArgs) => `Albums by ${a.name}`,
      },
      libraryMatches: {
        title: (a: SearchRelatedLibraryMatchesTitleArgs) => `In your library, matching ${a.name}`,
      },
      other: {
        title: (a: SearchRelatedOtherTitleArgs) => `Related to ${a.name}`,
      },
    },
    release: {
      album: {
        title: 'Album',
      },
      compilation: {
        title: 'Compilation',
      },
      extendedPlay: {
        title: 'EP',
      },
      live: {
        title: 'Live',
      },
      single: {
        title: 'Single',
      },
    },
    results: {
      albums: {
        empty: 'No albums found.',
        seeAll: {
          label: 'See all albums',
        },
      },
      announcement: {
        failed: 'Search failed',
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
        failed:
          'Some results may be missing. A music source did not answer in time. Search again in a moment.',
      },
      search: {
        failed: (a: SearchResultsSearchFailedArgs) => `Couldn't search. ${a.reason} Try again.`,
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
      item: {
        failed: (a: SearchSaveItemFailedArgs) => `Couldn't save ${a.title}. ${a.reason} Try again.`,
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
    source: {
      open: {
        action: (a: SearchSourceOpenActionArgs) => `Open in ${a.provider}`,
      },
    },
    start: {
      lede: {
        body: 'Search across music sources, save what you find to a library you own, then stream it from there.',
      },
      steps: {
        find: {
          title: 'Search every source',
        },
        label: 'How it works',
        save: {
          title: 'Save to your library',
        },
        stream: {
          title: 'Stream it from there',
        },
      },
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
      failed: (a: SearchTopMatchFailedArgs) =>
        `Couldn't search for ${a.name}. ${a.reason} Try again.`,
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
      count: (a: SearchUnreleasedCountArgs) =>
        a.count === 1 ? `${a.count} song` : `${a.count} songs`,
      empty: 'No unreleased songs found.',
      genius: {
        action: (a: SearchUnreleasedGeniusActionArgs) => `Open ${a.title} on Genius`,
      },
      list: {
        empty: 'No playable songs for this artist.',
        failed: (a: SearchUnreleasedListFailedArgs) =>
          `Couldn't load unreleased songs. ${a.reason} Try again.`,
        finding: {
          status: 'Still finding more…',
        },
        loading: {
          status: 'Loading unreleased songs…',
        },
        noMatch: {
          empty: (a: SearchUnreleasedListNoMatchEmptyArgs) => `No matches for “${a.query}”.`,
        },
        searching: {
          status: 'Searching these songs…',
        },
        slow: {
          status: 'This is taking longer than usual.',
        },
      },
      load: {
        failed: (a: SearchUnreleasedLoadFailedArgs) =>
          `Couldn't load unreleased songs. ${a.reason} Try again.`,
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
      listen: {
        action: (a: SearchVersionsListenActionArgs) => `Listen on ${a.provider}`,
      },
      open: {
        action: (a: SearchVersionsOpenActionArgs) => `Open on ${a.host}`,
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
      failed: (a: SearchWrongAlbumFailedArgs) => `Couldn't send that. ${a.reason} Try again.`,
      sending: {
        status: 'Sending…',
      },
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
      failed: (a: SettingsClearHistoryFailedArgs) =>
        `Couldn't clear your search history. ${a.reason} Try again.`,
    },
    danger: {
      title: 'Danger zone',
    },
    featured: {
      action: 'Resolve featured artists',
      body: 'Looks through your library for songs that credit featured artists and links them up.',
      failed: (a: SettingsFeaturedFailedArgs) =>
        `Couldn't resolve featured artists. ${a.reason} Try again.`,
      running: {
        status: 'Resolving…',
      },
      title: 'Featured artists',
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
      colour: {
        title: 'Colour theme',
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
