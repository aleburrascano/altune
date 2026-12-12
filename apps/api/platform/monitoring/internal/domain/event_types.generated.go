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
	ClientEventLibraryOpened             ClientEventType = "library_opened"
	ClientEventLibraryFirstPageShown     ClientEventType = "library_first_page_shown"
	ClientEventListEndNear               ClientEventType = "list_end_near"
	ClientEventNextPageShown             ClientEventType = "next_page_shown"
	ClientEventTrackRowShown             ClientEventType = "track_row_shown"
	ClientEventPlaylistChangeRequested   ClientEventType = "playlist_change_requested"
	ClientEventPlaylistChangeFinished    ClientEventType = "playlist_change_finished"
	ClientEventSelectionActionConfirmed  ClientEventType = "selection_action_confirmed"
	ClientEventSelectionActionFinished   ClientEventType = "selection_action_finished"
	ClientEventSaveRequested             ClientEventType = "save_requested"
	ClientEventRemoveRequested           ClientEventType = "remove_requested"
	ClientEventRemoveFinished            ClientEventType = "remove_finished"
	ClientEventActionPerformed           ClientEventType = "action_performed"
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
	string(ClientEventLibraryOpened):             ClientEventLibraryOpened,
	string(ClientEventLibraryFirstPageShown):     ClientEventLibraryFirstPageShown,
	string(ClientEventListEndNear):               ClientEventListEndNear,
	string(ClientEventNextPageShown):             ClientEventNextPageShown,
	string(ClientEventTrackRowShown):             ClientEventTrackRowShown,
	string(ClientEventPlaylistChangeRequested):   ClientEventPlaylistChangeRequested,
	string(ClientEventPlaylistChangeFinished):    ClientEventPlaylistChangeFinished,
	string(ClientEventSelectionActionConfirmed):  ClientEventSelectionActionConfirmed,
	string(ClientEventSelectionActionFinished):   ClientEventSelectionActionFinished,
	string(ClientEventSaveRequested):             ClientEventSaveRequested,
	string(ClientEventRemoveRequested):           ClientEventRemoveRequested,
	string(ClientEventRemoveFinished):            ClientEventRemoveFinished,
	string(ClientEventActionPerformed):           ClientEventActionPerformed,
}
