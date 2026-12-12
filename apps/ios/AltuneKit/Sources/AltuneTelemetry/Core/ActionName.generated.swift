public enum ActionName: String, CaseIterable, EventValue, Sendable {
    case appShellBoundaryRetry = "app-shell.boundary.retry"
    case appShellNotFoundGoHome = "app-shell.not-found.go-home"
    case appShellPasswordNoticeDismiss = "app-shell.password-notice.dismiss"
    case appShellTabSelect = "app-shell.tab.select"
}
