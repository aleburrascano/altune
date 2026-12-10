const pagingLoopsAwaitInOrder = {
  files: [
    'src/features/search/view/useLibraryMatches.ts',
    'src/features/library/view/library/useTracks.ts',
    'src/shared/apiClient/adapters/tracks.ts',
  ],
  rules: ['react-doctor/async-await-in-loop'],
};

const sequentialByDesignAwaitInLoop = {
  files: [
    'src/features/offline/shell/pinnedDownloadWorker.ts',
    'src/features/offline/shell/pinnedStore.ts',
    'src/shared/telemetry/shell/outbox.ts',
  ],
  rules: ['react-doctor/async-await-in-loop'],
};

const downloadAwaitedBeforeCancelCheck = {
  files: ['src/features/offline/shell/pinnedDownloadWorker.ts'],
  rules: ['react-doctor/async-defer-await'],
};

const nativeTailDrainRebuildsInOrder = {
  files: ['src/features/playback/adapters/native/rebuildNativeTail.ts'],
  rules: ['react-doctor/async-await-in-loop'],
};

const resetNativeRunsEvenWhenEmpty = {
  files: ['src/features/playback/adapters/native/loadNativeTrack.ts'],
  rules: ['react-doctor/async-defer-await'],
};

const moduleDoorsWaitForCallersToMoveOffInternals = {
  files: ['src/shared/*/index.ts'],
  rules: ['deslop/unused-file'],
};

const failureShownIsAnImpressionLogSyncedInEffect = {
  files: [
    'src/features/search/view/track/StatusBanners.tsx',
    'src/features/library/view/library/row/Failure.tsx',
    'src/shared/ui/view/primitives/Banner.tsx',
    'src/features/search/view/useReportQueryFailure.ts',
  ],
  rules: ['react-doctor/no-event-handler'],
};

const bannerChildrenOnlyPicksTelemetryMessage = {
  files: ['src/shared/ui/view/primitives/Banner.tsx'],
  rules: ['react-doctor/no-polymorphic-children'],
};

const recordEventIsFireAndForgetAndReadsNoQueryCache = {
  files: ['src/shared/telemetry/view/useRecordEvent.ts'],
  rules: ['react-doctor/query-mutation-missing-invalidation'],
};

const mediaSessionEffectsSyncTheBrowserMediaSession = {
  files: ['src/features/playback/view/useMediaSession.ts'],
  rules: ['react-doctor/no-event-handler'],
};

const progressValueFollowsPlaybackPosition = {
  files: ['src/features/playback/view/useScrubberGesture.ts'],
  rules: ['react-doctor/no-pass-data-to-parent'],
};

const closeGuardsClearOnlyOnceTheParentHasClosedTheSurface = {
  files: ['src/features/library/view/useSingleFlightAction.ts'],
  rules: ['react-doctor/no-event-handler'],
};

const remainingPlaylistsLoadFollowsLoadedPages = {
  files: ['src/features/library/view/playlists/useView.ts'],
  rules: ['react-doctor/no-event-handler'],
};

const slateExpiryArrivesAsServerData = {
  files: ['src/features/search/view/useSearchRefresh.ts'],
  rules: ['react-doctor/no-event-handler'],
};

const screenReaderAnnouncementSyncsAnExternalSystem = {
  files: ['src/shared/ui/view/useAnnounceChange.ts'],
  rules: ['react-doctor/no-event-handler'],
};

const relatedRailIsCappedAtTwentyTracks = {
  files: ['src/features/search/view/related/TracksSection.tsx'],
  rules: ['react-doctor/rn-no-scrollview-mapped-list'],
};

const libraryChipsRailIsTheFixedChipsConstant = {
  files: ['src/features/library/view/library/Chips.tsx'],
  rules: ['react-doctor/rn-no-scrollview-mapped-list'],
};

const passwordHintIsFormTextNotACredential = {
  files: ['src/features/account/core/validation.ts'],
  rules: ['react-doctor/no-secrets-in-client-code'],
};

const resultSignatureIsASearchResultIdentityNotACryptoSignature = {
  files: ['src/features/search/view/useResultTap.ts'],
  rules: ['react-doctor/insecure-crypto-risk'],
};

export default {
  surfaces: { ciFailure: { includeTags: ['design'] } },
  rules: {
    'react-doctor/rn-no-raw-text': 'off',
    'react-doctor/rn-prefer-reanimated': 'off',
    'react-doctor/no-multi-comp': 'off',
    'react-doctor/jsx-no-jsx-as-prop': 'off',
    'deslop/unused-dev-dependency': 'off',
  },
  ignore: {
    overrides: [
      {
        files: ['eslint/**', 'jest/**', 'src/**/__tests__/**'],
        rules: [
          'react-doctor/js-combine-iterations',
          'react-doctor/no-dynamic-import-path',
          'react-doctor/js-set-map-lookups',
          'react-doctor/no-json-parse-stringify-clone',
        ],
      },
      {
        files: [
          'src/shared/ui/view/keyboard/keyboard.ios.tsx',
          'src/shared/ui/view/keyboard/keyboard.tsx',
          'src/shared/ui/view/keyboard/keyboard.web.tsx',
          'src/shared/ui/view/keyboard/keyboardAreas.tsx',
        ],
        rules: ['react-doctor/only-export-components'],
      },
      pagingLoopsAwaitInOrder,
      sequentialByDesignAwaitInLoop,
      downloadAwaitedBeforeCancelCheck,
      nativeTailDrainRebuildsInOrder,
      resetNativeRunsEvenWhenEmpty,
      moduleDoorsWaitForCallersToMoveOffInternals,
      failureShownIsAnImpressionLogSyncedInEffect,
      bannerChildrenOnlyPicksTelemetryMessage,
      mediaSessionEffectsSyncTheBrowserMediaSession,
      recordEventIsFireAndForgetAndReadsNoQueryCache,
      progressValueFollowsPlaybackPosition,
      closeGuardsClearOnlyOnceTheParentHasClosedTheSurface,
      remainingPlaylistsLoadFollowsLoadedPages,
      slateExpiryArrivesAsServerData,
      screenReaderAnnouncementSyncsAnExternalSystem,
      relatedRailIsCappedAtTwentyTracks,
      libraryChipsRailIsTheFixedChipsConstant,
      passwordHintIsFormTextNotACredential,
      resultSignatureIsASearchResultIdentityNotACryptoSignature,
    ],
  },
};
