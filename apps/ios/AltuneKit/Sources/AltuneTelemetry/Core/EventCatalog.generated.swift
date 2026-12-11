public enum EventType: String, CaseIterable, Codable, Sendable {
    case resultsShown = "results_shown"
    case resultClicked = "result_clicked"
    case play
    case skip
    case completed
    case libraryAdd = "library_add"
    case wrongAlbum = "wrong_album"
    case searchFailed = "search_failed"
    case searchDegraded = "search_degraded"
    case playbackHealth = "playback_health"
    case searchDetailHealth = "search_detail_health"
    case downloadUi = "download_ui"
    case clientError = "client_error"
    case userAction = "user_action"
    case failureShown = "failure_shown"
    case sseReconnect = "sse_reconnect"
    case outboxFlushFailed = "outbox_flush_failed"
    case downloadFailed = "download_failed"
    case screenView = "screen_view"
    case playStart = "play_start"
    case signinSubmitted = "signin_submitted"
    case sessionEstablished = "session_established"
    case oauthStarted = "oauth_started"
    case oauthReturned = "oauth_returned"
    case oauthFinished = "oauth_finished"
    case signupSubmitted = "signup_submitted"
    case signupResult = "signup_result"
    case mailRequestSent = "mail_request_sent"
    case mailHandoffReported = "mail_handoff_reported"
    case recoverSubmitted = "recover_submitted"
    case checkEmailNoticeShown = "check_email_notice_shown"
    case authLinkOpened = "auth_link_opened"
    case linkOutcomeShown = "link_outcome_shown"
    case passwordSubmitted = "password_submitted"
    case passwordUpdated = "password_updated"
    case othersRevokeFinished = "others_revoke_finished"
    case appOpened = "app_opened"
    case sessionResolved = "session_resolved"
    case refreshStarted = "refresh_started"
    case refreshDone = "refresh_done"
    case refreshFailed = "refresh_failed"
    case sessionState = "session_state"
    case signoutConfirmed = "signout_confirmed"
    case signedOutScreenShown = "signed_out_screen_shown"
    case signoutFinished = "signout_finished"
    case processStarted = "process_started"
    case appUsable = "app_usable"
    case firstFrame = "first_frame"
    case appForegrounded = "app_foregrounded"
    case appBackgrounded = "app_backgrounded"
    case navTapped = "nav_tapped"
    case screenContentVisible = "screen_content_visible"
    case tapReceived = "tap_received"
    case nextFramePainted = "next_frame_painted"
    case pageLoaded = "page_loaded"
    case pageHidden = "page_hidden"
    case hangBegan = "hang_began"
    case hangEnded = "hang_ended"
    case animationSampled = "animation_sampled"
    case sessionStarted = "session_started"
    case sessionEnded = "session_ended"
    case userDayEnded = "user_day_ended"
    case playRequested = "play_requested"
    case audioAudible = "audio_audible"
    case trackEnded = "track_ended"
    case trackLeft = "track_left"
    case queueRestored = "queue_restored"
    case clearHistoryConfirmed = "clear_history_confirmed"
    case historyClearFinished = "history_clear_finished"
    case searchHistoryRead = "search_history_read"
    case backfillTapped = "backfill_tapped"
    case backfillFinished = "backfill_finished"
    case removeDownloadsConfirmed = "remove_downloads_confirmed"
    case removeResultShown = "remove_result_shown"
    case trackSaveRequested = "track_save_requested"
    case trackPlayable = "track_playable"
    case acquireFinished = "acquire_finished"
    case retryTapped = "retry_tapped"
    case downloadBarShowsTrackName = "download_bar_shows_track_name"
    case serverStateChanged = "server_state_changed"
    case statusShown = "status_shown"
    case gradeWritten = "grade_written"
    case versionChecked = "version_checked"
    case lengthMeasured = "length_measured"
    case wrongSongWindowClosed = "wrong_song_window_closed"
    case sourceFormatWritten = "source_format_written"
    case trackBelowFloor = "track_below_floor"
    case upgradeStored = "upgrade_stored"
    case libraryOpened = "library_opened"
    case libraryFirstPageShown = "library_first_page_shown"
    case listEndNear = "list_end_near"
    case nextPageShown = "next_page_shown"
    case trackRowShown = "track_row_shown"
    case playlistChangeRequested = "playlist_change_requested"
    case playlistChangeFinished = "playlist_change_finished"
    case selectionActionConfirmed = "selection_action_confirmed"
    case selectionActionFinished = "selection_action_finished"
    case changeAcknowledged = "change_acknowledged"
    case changeVisible = "change_visible"
    case deleteAcknowledged = "delete_acknowledged"
    case libraryReconciled = "library_reconciled"
    case changeRequested = "change_requested"
    case changeOutcomeKnown = "change_outcome_known"
    case listShown = "list_shown"
    case playlistOrGroupShown = "playlist_or_group_shown"
    case groupTracksRead = "group_tracks_read"
    case groupOpened = "group_opened"
    case groupSessionEnded = "group_session_ended"
    case idleMinuteCounted = "idle_minute_counted"
    case saveRequested = "save_requested"
    case saveReady = "save_ready"
    case saveFinished = "save_finished"
    case saveStateShown = "save_state_shown"
    case savedListShown = "saved_list_shown"
    case savedVerified = "saved_verified"
    case storageShown = "storage_shown"
    case removeRequested = "remove_requested"
    case removeFinished = "remove_finished"
    case searchSubmitted = "search_submitted"
    case suggestRequested = "suggest_requested"
    case suggestionsShown = "suggestions_shown"
    case suggestionPicked = "suggestion_picked"
    case resultPicked = "result_picked"
    case searchEnded = "search_ended"
    case correctionResolved = "correction_resolved"
    case scrolledToEndOfPage = "scrolled_to_end_of_page"
    case resultTapped = "result_tapped"
    case detailShown = "detail_shown"
    case detailSettled = "detail_settled"
    case detailLeft = "detail_left"
    case discoverOpened = "discover_opened"
    case discoverShown = "discover_shown"
    case discoverLeft = "discover_left"
    case addTapped = "add_tapped"
    case rowShowsAdded = "row_shows_added"
    case trackCreatedResponse = "track_created_response"

    public var isOperational: Bool {
        switch self {
        case .resultsShown: return false
        case .resultClicked: return false
        case .play: return false
        case .skip: return false
        case .completed: return false
        case .libraryAdd: return false
        case .wrongAlbum: return false
        case .searchFailed: return false
        case .searchDegraded: return false
        case .playbackHealth: return true
        case .searchDetailHealth: return true
        case .downloadUi: return true
        case .clientError: return true
        case .userAction: return true
        case .failureShown: return true
        case .sseReconnect: return true
        case .outboxFlushFailed: return true
        case .downloadFailed: return true
        case .screenView: return true
        case .playStart: return true
        case .signinSubmitted: return true
        case .sessionEstablished: return true
        case .oauthStarted: return true
        case .oauthReturned: return true
        case .oauthFinished: return true
        case .signupSubmitted: return true
        case .signupResult: return true
        case .mailRequestSent: return true
        case .mailHandoffReported: return true
        case .recoverSubmitted: return true
        case .checkEmailNoticeShown: return true
        case .authLinkOpened: return true
        case .linkOutcomeShown: return true
        case .passwordSubmitted: return true
        case .passwordUpdated: return true
        case .othersRevokeFinished: return true
        case .appOpened: return true
        case .sessionResolved: return true
        case .refreshStarted: return true
        case .refreshDone: return true
        case .refreshFailed: return true
        case .sessionState: return true
        case .signoutConfirmed: return true
        case .signedOutScreenShown: return true
        case .signoutFinished: return true
        case .processStarted: return true
        case .appUsable: return true
        case .firstFrame: return true
        case .appForegrounded: return true
        case .appBackgrounded: return true
        case .navTapped: return true
        case .screenContentVisible: return true
        case .tapReceived: return true
        case .nextFramePainted: return true
        case .pageLoaded: return true
        case .pageHidden: return true
        case .hangBegan: return true
        case .hangEnded: return true
        case .animationSampled: return true
        case .sessionStarted: return true
        case .sessionEnded: return true
        case .userDayEnded: return true
        case .playRequested: return true
        case .audioAudible: return true
        case .trackEnded: return true
        case .trackLeft: return true
        case .queueRestored: return true
        case .clearHistoryConfirmed: return true
        case .historyClearFinished: return true
        case .searchHistoryRead: return true
        case .backfillTapped: return true
        case .backfillFinished: return true
        case .removeDownloadsConfirmed: return true
        case .removeResultShown: return true
        case .trackSaveRequested: return true
        case .trackPlayable: return true
        case .acquireFinished: return true
        case .retryTapped: return true
        case .downloadBarShowsTrackName: return true
        case .serverStateChanged: return true
        case .statusShown: return true
        case .gradeWritten: return true
        case .versionChecked: return true
        case .lengthMeasured: return true
        case .wrongSongWindowClosed: return true
        case .sourceFormatWritten: return true
        case .trackBelowFloor: return true
        case .upgradeStored: return true
        case .libraryOpened: return true
        case .libraryFirstPageShown: return true
        case .listEndNear: return true
        case .nextPageShown: return true
        case .trackRowShown: return true
        case .playlistChangeRequested: return true
        case .playlistChangeFinished: return true
        case .selectionActionConfirmed: return true
        case .selectionActionFinished: return true
        case .changeAcknowledged: return true
        case .changeVisible: return true
        case .deleteAcknowledged: return true
        case .libraryReconciled: return true
        case .changeRequested: return true
        case .changeOutcomeKnown: return true
        case .listShown: return true
        case .playlistOrGroupShown: return true
        case .groupTracksRead: return true
        case .groupOpened: return true
        case .groupSessionEnded: return true
        case .idleMinuteCounted: return true
        case .saveRequested: return true
        case .saveReady: return true
        case .saveFinished: return true
        case .saveStateShown: return true
        case .savedListShown: return true
        case .savedVerified: return true
        case .storageShown: return true
        case .removeRequested: return true
        case .removeFinished: return true
        case .searchSubmitted: return false
        case .suggestRequested: return false
        case .suggestionsShown: return false
        case .suggestionPicked: return false
        case .resultPicked: return false
        case .searchEnded: return false
        case .correctionResolved: return false
        case .scrolledToEndOfPage: return false
        case .resultTapped: return false
        case .detailShown: return false
        case .detailSettled: return false
        case .detailLeft: return false
        case .discoverOpened: return false
        case .discoverShown: return false
        case .discoverLeft: return false
        case .addTapped: return false
        case .rowShowsAdded: return false
        case .trackCreatedResponse: return false
        }
    }
}

extension ClientEvent {
    public static func buildResultsShown(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .resultsShown, searchID: searchID, payload: payload)
    }

    public static func buildResultClicked(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .resultClicked, searchID: searchID, payload: payload)
    }

    public static func buildPlay(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .play, searchID: searchID, payload: payload)
    }

    public static func buildSkip(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .skip, searchID: searchID, payload: payload)
    }

    public static func buildCompleted(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .completed, searchID: searchID, payload: payload)
    }

    public static func buildLibraryAdd(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .libraryAdd, searchID: searchID, payload: payload)
    }

    public static func buildSearchFailed(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .searchFailed, searchID: searchID, payload: payload)
    }

    public static func buildSearchDegraded(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .searchDegraded, searchID: searchID, payload: payload)
    }

    public static func buildClientError(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .clientError, payload: payload)
    }

    public static func buildScreenView(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .screenView, payload: payload)
    }

    public static func buildPlayStart(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .playStart, payload: payload)
    }
}

public enum Screen: String, CaseIterable, Sendable {
    case search
    case track
    case album
    case artist
    case artistUnreleased = "artist_unreleased"
    case library
    case libraryAlbum = "library_album"
    case libraryArtist = "library_artist"
    case libraryPlaylist = "library_playlist"
    case libraryFeaturing = "library_featuring"
    case settings
    case signIn = "sign_in"
    case signUp = "sign_up"
    case forgotPassword = "forgot_password"
    case resetPassword = "reset_password"
    case checkEmail = "check_email"
    case linkFailure = "link_failure"
    case linkFailureInSession = "link_failure_in_session"
    case resetLinkExpired = "reset_link_expired"

    public var route: String {
        switch self {
        case .search: return "/search"
        case .track: return "/track/:provider/:externalId"
        case .album: return "/album/:provider/:externalId"
        case .artist: return "/artist/:provider/:externalId"
        case .artistUnreleased: return "/artist/:provider/:externalId/unreleased"
        case .library: return "/library"
        case .libraryAlbum: return "/library/albums/:identityKey"
        case .libraryArtist: return "/library/artists/:identityKey"
        case .libraryPlaylist: return "/library/playlists/:playlistId"
        case .libraryFeaturing: return "/library/featuring"
        case .settings: return "/settings"
        case .signIn: return "/sign-in"
        case .signUp: return "/sign-up"
        case .forgotPassword: return "/forgot-password"
        case .resetPassword: return "/reset-password"
        case .checkEmail: return "/check-email"
        case .linkFailure: return "/link-failure"
        case .linkFailureInSession: return "/link-failure/session"
        case .resetLinkExpired: return "/reset-password/expired"
        }
    }

    public var isSignedIn: Bool {
        switch self {
        case .search: return true
        case .track: return true
        case .album: return true
        case .artist: return true
        case .artistUnreleased: return true
        case .library: return true
        case .libraryAlbum: return true
        case .libraryArtist: return true
        case .libraryPlaylist: return true
        case .libraryFeaturing: return true
        case .settings: return true
        case .signIn: return false
        case .signUp: return false
        case .forgotPassword: return false
        case .resetPassword: return true
        case .checkEmail: return false
        case .linkFailure: return false
        case .linkFailureInSession: return true
        case .resetLinkExpired: return true
        }
    }
}
