package domain

type ClientEventType string

const (
	ClientEventPlaybackHealth      ClientEventType = "playback_health"
	ClientEventSearchDetailHealth  ClientEventType = "search_detail_health"
	ClientEventDownloadUi          ClientEventType = "download_ui"
	ClientEventLegacyDetailHealth  ClientEventType = "detail_health"
	ClientEventLegacyAcquisitionUi ClientEventType = "acquisition_ui"
	ClientEventClientError         ClientEventType = "client_error"
	ClientEventUserAction          ClientEventType = "user_action"
	ClientEventFailureShown        ClientEventType = "failure_shown"
	ClientEventSseReconnect        ClientEventType = "sse_reconnect"
	ClientEventOutboxFlushFailed   ClientEventType = "outbox_flush_failed"
	ClientEventDownloadFailed      ClientEventType = "download_failed"
	ClientEventScreenView          ClientEventType = "screen_view"
	ClientEventPlayStart           ClientEventType = "play_start"
	ClientEventActionPerformed     ClientEventType = "action_performed"
)

var clientEventTypes = map[string]ClientEventType{
	string(ClientEventPlaybackHealth):      ClientEventPlaybackHealth,
	string(ClientEventSearchDetailHealth):  ClientEventSearchDetailHealth,
	string(ClientEventDownloadUi):          ClientEventDownloadUi,
	string(ClientEventLegacyDetailHealth):  ClientEventSearchDetailHealth,
	string(ClientEventLegacyAcquisitionUi): ClientEventDownloadUi,
	string(ClientEventClientError):         ClientEventClientError,
	string(ClientEventUserAction):          ClientEventUserAction,
	string(ClientEventFailureShown):        ClientEventFailureShown,
	string(ClientEventSseReconnect):        ClientEventSseReconnect,
	string(ClientEventOutboxFlushFailed):   ClientEventOutboxFlushFailed,
	string(ClientEventDownloadFailed):      ClientEventDownloadFailed,
	string(ClientEventScreenView):          ClientEventScreenView,
	string(ClientEventPlayStart):           ClientEventPlayStart,
	string(ClientEventActionPerformed):     ClientEventActionPerformed,
}
