package domain

type OpenEventType string

const (
	OpenEventFailureShown          OpenEventType = "failure_shown"
	OpenEventScreenView            OpenEventType = "screen_view"
	OpenEventSigninSubmitted       OpenEventType = "signin_submitted"
	OpenEventOauthStarted          OpenEventType = "oauth_started"
	OpenEventOauthReturned         OpenEventType = "oauth_returned"
	OpenEventOauthFinished         OpenEventType = "oauth_finished"
	OpenEventSignupSubmitted       OpenEventType = "signup_submitted"
	OpenEventSignupResult          OpenEventType = "signup_result"
	OpenEventMailRequestSent       OpenEventType = "mail_request_sent"
	OpenEventMailHandoffReported   OpenEventType = "mail_handoff_reported"
	OpenEventRecoverSubmitted      OpenEventType = "recover_submitted"
	OpenEventCheckEmailNoticeShown OpenEventType = "check_email_notice_shown"
	OpenEventAuthLinkOpened        OpenEventType = "auth_link_opened"
	OpenEventLinkOutcomeShown      OpenEventType = "link_outcome_shown"
	OpenEventPasswordSubmitted     OpenEventType = "password_submitted"
	OpenEventAppOpened             OpenEventType = "app_opened"
	OpenEventSessionResolved       OpenEventType = "session_resolved"
	OpenEventSignedOutScreenShown  OpenEventType = "signed_out_screen_shown"
	OpenEventProcessStarted        OpenEventType = "process_started"
	OpenEventAppUsable             OpenEventType = "app_usable"
	OpenEventFirstFrame            OpenEventType = "first_frame"
)

var openEventTypes = map[string]OpenEventType{
	"failure_shown":            OpenEventFailureShown,
	"screen_view":              OpenEventScreenView,
	"signin_submitted":         OpenEventSigninSubmitted,
	"oauth_started":            OpenEventOauthStarted,
	"oauth_returned":           OpenEventOauthReturned,
	"oauth_finished":           OpenEventOauthFinished,
	"signup_submitted":         OpenEventSignupSubmitted,
	"signup_result":            OpenEventSignupResult,
	"mail_request_sent":        OpenEventMailRequestSent,
	"mail_handoff_reported":    OpenEventMailHandoffReported,
	"recover_submitted":        OpenEventRecoverSubmitted,
	"check_email_notice_shown": OpenEventCheckEmailNoticeShown,
	"auth_link_opened":         OpenEventAuthLinkOpened,
	"link_outcome_shown":       OpenEventLinkOutcomeShown,
	"password_submitted":       OpenEventPasswordSubmitted,
	"app_opened":               OpenEventAppOpened,
	"session_resolved":         OpenEventSessionResolved,
	"signed_out_screen_shown":  OpenEventSignedOutScreenShown,
	"process_started":          OpenEventProcessStarted,
	"app_usable":               OpenEventAppUsable,
	"first_frame":              OpenEventFirstFrame,
}

var sessionlessEventTypes = map[string]bool{
	"signin_submitted":         true,
	"oauth_started":            true,
	"oauth_returned":           true,
	"oauth_finished":           true,
	"signup_submitted":         true,
	"signup_result":            true,
	"mail_request_sent":        true,
	"mail_handoff_reported":    true,
	"recover_submitted":        true,
	"check_email_notice_shown": true,
	"auth_link_opened":         true,
	"link_outcome_shown":       true,
	"password_submitted":       true,
	"signed_out_screen_shown":  true,
}

var sessionConditions = map[string]sessionCondition{
	"failure_shown": {field: "area", values: map[string]bool{
		"signin":  true,
		"signup":  true,
		"recover": true,
		"link":    true,
	}},
	"screen_view": {field: "screen", values: map[string]bool{
		"sign_in":         true,
		"sign_up":         true,
		"forgot_password": true,
		"check_email":     true,
		"link_failure":    true,
		"auth_callback":   true,
		"auth_confirm":    true,
		"auth_recovery":   true,
	}},
}

var openScreenRoutes = map[string]string{
	"sign_in":         "/sign-in",
	"sign_up":         "/sign-up",
	"forgot_password": "/forgot-password",
	"check_email":     "/check-email",
	"link_failure":    "/link-failure",
	"auth_callback":   "/auth/callback",
	"auth_confirm":    "/auth/confirm",
	"auth_recovery":   "/auth/recovery",
}
