package domain

type ClientEventType string

const (
	ClientEventPlaybackHealth            ClientEventType = "playback_health"
	ClientEventSearchDetailHealth        ClientEventType = "search_detail_health"
	ClientEventDownloadUi                ClientEventType = "download_ui"
	ClientEventLegacyDetailHealth        ClientEventType = "detail_health"
	ClientEventLegacyAcquisitionUi       ClientEventType = "acquisition_ui"
	ClientEventClientError               ClientEventType = "client_error"
	ClientEventUserAction                ClientEventType = "user_action"
	ClientEventFailureShown              ClientEventType = "failure_shown"
	ClientEventSseReconnect              ClientEventType = "sse_reconnect"
	ClientEventOutboxFlushFailed         ClientEventType = "outbox_flush_failed"
	ClientEventDownloadFailed            ClientEventType = "download_failed"
	ClientEventScreenView                ClientEventType = "screen_view"
	ClientEventPlayStart                 ClientEventType = "play_start"
	ClientEventSigninSubmitted           ClientEventType = "signin_submitted"
	ClientEventSessionEstablished        ClientEventType = "session_established"
	ClientEventOauthStarted              ClientEventType = "oauth_started"
	ClientEventOauthReturned             ClientEventType = "oauth_returned"
	ClientEventOauthFinished             ClientEventType = "oauth_finished"
	ClientEventSignupSubmitted           ClientEventType = "signup_submitted"
	ClientEventSignupResult              ClientEventType = "signup_result"
	ClientEventMailRequestSent           ClientEventType = "mail_request_sent"
	ClientEventMailHandoffReported       ClientEventType = "mail_handoff_reported"
	ClientEventRecoverSubmitted          ClientEventType = "recover_submitted"
	ClientEventCheckEmailNoticeShown     ClientEventType = "check_email_notice_shown"
	ClientEventAuthLinkOpened            ClientEventType = "auth_link_opened"
	ClientEventLinkOutcomeShown          ClientEventType = "link_outcome_shown"
	ClientEventPasswordSubmitted         ClientEventType = "password_submitted"
	ClientEventPasswordUpdated           ClientEventType = "password_updated"
	ClientEventOthersRevokeFinished      ClientEventType = "others_revoke_finished"
	ClientEventAppOpened                 ClientEventType = "app_opened"
	ClientEventSessionResolved           ClientEventType = "session_resolved"
	ClientEventRefreshStarted            ClientEventType = "refresh_started"
	ClientEventRefreshDone               ClientEventType = "refresh_done"
	ClientEventRefreshFailed             ClientEventType = "refresh_failed"
	ClientEventSessionState              ClientEventType = "session_state"
	ClientEventSignoutConfirmed          ClientEventType = "signout_confirmed"
	ClientEventSignedOutScreenShown      ClientEventType = "signed_out_screen_shown"
	ClientEventSignoutFinished           ClientEventType = "signout_finished"
	ClientEventProcessStarted            ClientEventType = "process_started"
	ClientEventAppUsable                 ClientEventType = "app_usable"
	ClientEventFirstFrame                ClientEventType = "first_frame"
	ClientEventAppForegrounded           ClientEventType = "app_foregrounded"
	ClientEventAppBackgrounded           ClientEventType = "app_backgrounded"
	ClientEventNavTapped                 ClientEventType = "nav_tapped"
	ClientEventScreenContentVisible      ClientEventType = "screen_content_visible"
	ClientEventTapReceived               ClientEventType = "tap_received"
	ClientEventNextFramePainted          ClientEventType = "next_frame_painted"
	ClientEventPageLoaded                ClientEventType = "page_loaded"
	ClientEventPageHidden                ClientEventType = "page_hidden"
	ClientEventHangBegan                 ClientEventType = "hang_began"
	ClientEventHangEnded                 ClientEventType = "hang_ended"
	ClientEventAnimationSampled          ClientEventType = "animation_sampled"
	ClientEventSessionStarted            ClientEventType = "session_started"
	ClientEventSessionEnded              ClientEventType = "session_ended"
	ClientEventUserDayEnded              ClientEventType = "user_day_ended"
	ClientEventPlayRequested             ClientEventType = "play_requested"
	ClientEventAudioAudible              ClientEventType = "audio_audible"
	ClientEventTrackEnded                ClientEventType = "track_ended"
	ClientEventTrackLeft                 ClientEventType = "track_left"
	ClientEventQueueRestored             ClientEventType = "queue_restored"
	ClientEventClearHistoryConfirmed     ClientEventType = "clear_history_confirmed"
	ClientEventHistoryClearFinished      ClientEventType = "history_clear_finished"
	ClientEventSearchHistoryRead         ClientEventType = "search_history_read"
	ClientEventBackfillTapped            ClientEventType = "backfill_tapped"
	ClientEventBackfillFinished          ClientEventType = "backfill_finished"
	ClientEventRemoveDownloadsConfirmed  ClientEventType = "remove_downloads_confirmed"
	ClientEventRemoveResultShown         ClientEventType = "remove_result_shown"
	ClientEventTrackSaveRequested        ClientEventType = "track_save_requested"
	ClientEventTrackPlayable             ClientEventType = "track_playable"
	ClientEventAcquireFinished           ClientEventType = "acquire_finished"
	ClientEventRetryTapped               ClientEventType = "retry_tapped"
	ClientEventDownloadBarShowsTrackName ClientEventType = "download_bar_shows_track_name"
	ClientEventServerStateChanged        ClientEventType = "server_state_changed"
	ClientEventStatusShown               ClientEventType = "status_shown"
	ClientEventGradeWritten              ClientEventType = "grade_written"
	ClientEventVersionChecked            ClientEventType = "version_checked"
	ClientEventLengthMeasured            ClientEventType = "length_measured"
	ClientEventWrongSongWindowClosed     ClientEventType = "wrong_song_window_closed"
	ClientEventSourceFormatWritten       ClientEventType = "source_format_written"
	ClientEventTrackBelowFloor           ClientEventType = "track_below_floor"
	ClientEventUpgradeStored             ClientEventType = "upgrade_stored"
	ClientEventLibraryOpened             ClientEventType = "library_opened"
	ClientEventLibraryFirstPageShown     ClientEventType = "library_first_page_shown"
	ClientEventListEndNear               ClientEventType = "list_end_near"
	ClientEventNextPageShown             ClientEventType = "next_page_shown"
	ClientEventTrackRowShown             ClientEventType = "track_row_shown"
	ClientEventPlaylistChangeRequested   ClientEventType = "playlist_change_requested"
	ClientEventPlaylistChangeFinished    ClientEventType = "playlist_change_finished"
	ClientEventSelectionActionConfirmed  ClientEventType = "selection_action_confirmed"
	ClientEventSelectionActionFinished   ClientEventType = "selection_action_finished"
	ClientEventChangeAcknowledged        ClientEventType = "change_acknowledged"
	ClientEventChangeVisible             ClientEventType = "change_visible"
	ClientEventDeleteAcknowledged        ClientEventType = "delete_acknowledged"
	ClientEventLibraryReconciled         ClientEventType = "library_reconciled"
	ClientEventChangeRequested           ClientEventType = "change_requested"
	ClientEventChangeOutcomeKnown        ClientEventType = "change_outcome_known"
	ClientEventListShown                 ClientEventType = "list_shown"
	ClientEventPlaylistOrGroupShown      ClientEventType = "playlist_or_group_shown"
	ClientEventGroupTracksRead           ClientEventType = "group_tracks_read"
	ClientEventGroupOpened               ClientEventType = "group_opened"
	ClientEventGroupSessionEnded         ClientEventType = "group_session_ended"
	ClientEventIdleMinuteCounted         ClientEventType = "idle_minute_counted"
	ClientEventSaveRequested             ClientEventType = "save_requested"
	ClientEventSaveReady                 ClientEventType = "save_ready"
	ClientEventSaveFinished              ClientEventType = "save_finished"
	ClientEventSaveStateShown            ClientEventType = "save_state_shown"
	ClientEventSavedListShown            ClientEventType = "saved_list_shown"
	ClientEventSavedVerified             ClientEventType = "saved_verified"
	ClientEventStorageShown              ClientEventType = "storage_shown"
	ClientEventRemoveRequested           ClientEventType = "remove_requested"
	ClientEventRemoveFinished            ClientEventType = "remove_finished"
)

var clientEventTypes = map[string]ClientEventType{
	string(ClientEventPlaybackHealth):            ClientEventPlaybackHealth,
	string(ClientEventSearchDetailHealth):        ClientEventSearchDetailHealth,
	string(ClientEventDownloadUi):                ClientEventDownloadUi,
	string(ClientEventLegacyDetailHealth):        ClientEventSearchDetailHealth,
	string(ClientEventLegacyAcquisitionUi):       ClientEventDownloadUi,
	string(ClientEventClientError):               ClientEventClientError,
	string(ClientEventUserAction):                ClientEventUserAction,
	string(ClientEventFailureShown):              ClientEventFailureShown,
	string(ClientEventSseReconnect):              ClientEventSseReconnect,
	string(ClientEventOutboxFlushFailed):         ClientEventOutboxFlushFailed,
	string(ClientEventDownloadFailed):            ClientEventDownloadFailed,
	string(ClientEventScreenView):                ClientEventScreenView,
	string(ClientEventPlayStart):                 ClientEventPlayStart,
	string(ClientEventSigninSubmitted):           ClientEventSigninSubmitted,
	string(ClientEventSessionEstablished):        ClientEventSessionEstablished,
	string(ClientEventOauthStarted):              ClientEventOauthStarted,
	string(ClientEventOauthReturned):             ClientEventOauthReturned,
	string(ClientEventOauthFinished):             ClientEventOauthFinished,
	string(ClientEventSignupSubmitted):           ClientEventSignupSubmitted,
	string(ClientEventSignupResult):              ClientEventSignupResult,
	string(ClientEventMailRequestSent):           ClientEventMailRequestSent,
	string(ClientEventMailHandoffReported):       ClientEventMailHandoffReported,
	string(ClientEventRecoverSubmitted):          ClientEventRecoverSubmitted,
	string(ClientEventCheckEmailNoticeShown):     ClientEventCheckEmailNoticeShown,
	string(ClientEventAuthLinkOpened):            ClientEventAuthLinkOpened,
	string(ClientEventLinkOutcomeShown):          ClientEventLinkOutcomeShown,
	string(ClientEventPasswordSubmitted):         ClientEventPasswordSubmitted,
	string(ClientEventPasswordUpdated):           ClientEventPasswordUpdated,
	string(ClientEventOthersRevokeFinished):      ClientEventOthersRevokeFinished,
	string(ClientEventAppOpened):                 ClientEventAppOpened,
	string(ClientEventSessionResolved):           ClientEventSessionResolved,
	string(ClientEventRefreshStarted):            ClientEventRefreshStarted,
	string(ClientEventRefreshDone):               ClientEventRefreshDone,
	string(ClientEventRefreshFailed):             ClientEventRefreshFailed,
	string(ClientEventSessionState):              ClientEventSessionState,
	string(ClientEventSignoutConfirmed):          ClientEventSignoutConfirmed,
	string(ClientEventSignedOutScreenShown):      ClientEventSignedOutScreenShown,
	string(ClientEventSignoutFinished):           ClientEventSignoutFinished,
	string(ClientEventProcessStarted):            ClientEventProcessStarted,
	string(ClientEventAppUsable):                 ClientEventAppUsable,
	string(ClientEventFirstFrame):                ClientEventFirstFrame,
	string(ClientEventAppForegrounded):           ClientEventAppForegrounded,
	string(ClientEventAppBackgrounded):           ClientEventAppBackgrounded,
	string(ClientEventNavTapped):                 ClientEventNavTapped,
	string(ClientEventScreenContentVisible):      ClientEventScreenContentVisible,
	string(ClientEventTapReceived):               ClientEventTapReceived,
	string(ClientEventNextFramePainted):          ClientEventNextFramePainted,
	string(ClientEventPageLoaded):                ClientEventPageLoaded,
	string(ClientEventPageHidden):                ClientEventPageHidden,
	string(ClientEventHangBegan):                 ClientEventHangBegan,
	string(ClientEventHangEnded):                 ClientEventHangEnded,
	string(ClientEventAnimationSampled):          ClientEventAnimationSampled,
	string(ClientEventSessionStarted):            ClientEventSessionStarted,
	string(ClientEventSessionEnded):              ClientEventSessionEnded,
	string(ClientEventUserDayEnded):              ClientEventUserDayEnded,
	string(ClientEventPlayRequested):             ClientEventPlayRequested,
	string(ClientEventAudioAudible):              ClientEventAudioAudible,
	string(ClientEventTrackEnded):                ClientEventTrackEnded,
	string(ClientEventTrackLeft):                 ClientEventTrackLeft,
	string(ClientEventQueueRestored):             ClientEventQueueRestored,
	string(ClientEventClearHistoryConfirmed):     ClientEventClearHistoryConfirmed,
	string(ClientEventHistoryClearFinished):      ClientEventHistoryClearFinished,
	string(ClientEventSearchHistoryRead):         ClientEventSearchHistoryRead,
	string(ClientEventBackfillTapped):            ClientEventBackfillTapped,
	string(ClientEventBackfillFinished):          ClientEventBackfillFinished,
	string(ClientEventRemoveDownloadsConfirmed):  ClientEventRemoveDownloadsConfirmed,
	string(ClientEventRemoveResultShown):         ClientEventRemoveResultShown,
	string(ClientEventTrackSaveRequested):        ClientEventTrackSaveRequested,
	string(ClientEventTrackPlayable):             ClientEventTrackPlayable,
	string(ClientEventAcquireFinished):           ClientEventAcquireFinished,
	string(ClientEventRetryTapped):               ClientEventRetryTapped,
	string(ClientEventDownloadBarShowsTrackName): ClientEventDownloadBarShowsTrackName,
	string(ClientEventServerStateChanged):        ClientEventServerStateChanged,
	string(ClientEventStatusShown):               ClientEventStatusShown,
	string(ClientEventGradeWritten):              ClientEventGradeWritten,
	string(ClientEventVersionChecked):            ClientEventVersionChecked,
	string(ClientEventLengthMeasured):            ClientEventLengthMeasured,
	string(ClientEventWrongSongWindowClosed):     ClientEventWrongSongWindowClosed,
	string(ClientEventSourceFormatWritten):       ClientEventSourceFormatWritten,
	string(ClientEventTrackBelowFloor):           ClientEventTrackBelowFloor,
	string(ClientEventUpgradeStored):             ClientEventUpgradeStored,
	string(ClientEventLibraryOpened):             ClientEventLibraryOpened,
	string(ClientEventLibraryFirstPageShown):     ClientEventLibraryFirstPageShown,
	string(ClientEventListEndNear):               ClientEventListEndNear,
	string(ClientEventNextPageShown):             ClientEventNextPageShown,
	string(ClientEventTrackRowShown):             ClientEventTrackRowShown,
	string(ClientEventPlaylistChangeRequested):   ClientEventPlaylistChangeRequested,
	string(ClientEventPlaylistChangeFinished):    ClientEventPlaylistChangeFinished,
	string(ClientEventSelectionActionConfirmed):  ClientEventSelectionActionConfirmed,
	string(ClientEventSelectionActionFinished):   ClientEventSelectionActionFinished,
	string(ClientEventChangeAcknowledged):        ClientEventChangeAcknowledged,
	string(ClientEventChangeVisible):             ClientEventChangeVisible,
	string(ClientEventDeleteAcknowledged):        ClientEventDeleteAcknowledged,
	string(ClientEventLibraryReconciled):         ClientEventLibraryReconciled,
	string(ClientEventChangeRequested):           ClientEventChangeRequested,
	string(ClientEventChangeOutcomeKnown):        ClientEventChangeOutcomeKnown,
	string(ClientEventListShown):                 ClientEventListShown,
	string(ClientEventPlaylistOrGroupShown):      ClientEventPlaylistOrGroupShown,
	string(ClientEventGroupTracksRead):           ClientEventGroupTracksRead,
	string(ClientEventGroupOpened):               ClientEventGroupOpened,
	string(ClientEventGroupSessionEnded):         ClientEventGroupSessionEnded,
	string(ClientEventIdleMinuteCounted):         ClientEventIdleMinuteCounted,
	string(ClientEventSaveRequested):             ClientEventSaveRequested,
	string(ClientEventSaveReady):                 ClientEventSaveReady,
	string(ClientEventSaveFinished):              ClientEventSaveFinished,
	string(ClientEventSaveStateShown):            ClientEventSaveStateShown,
	string(ClientEventSavedListShown):            ClientEventSavedListShown,
	string(ClientEventSavedVerified):             ClientEventSavedVerified,
	string(ClientEventStorageShown):              ClientEventStorageShown,
	string(ClientEventRemoveRequested):           ClientEventRemoveRequested,
	string(ClientEventRemoveFinished):            ClientEventRemoveFinished,
}
