import Testing

@Suite(.timeLimit(.minutes(1)))
struct SettingsActionEventsTests {
    @Test("[settings.clear-history.open] the control records its catalog id")
    func settingsClearHistoryOpen() {
        ActionEventAssert.recorded("settings.clear-history.open")
    }

    @Test("[settings.sign-out.open] the control records its catalog id")
    func settingsSignOutOpen() {
        ActionEventAssert.recorded("settings.sign-out.open")
    }

    @Test("[settings.backfill.run] the control records its catalog id")
    func settingsBackfillRun() {
        ActionEventAssert.recorded("settings.backfill.run")
    }

    @Test("[settings.clear-history.cancel] the control records its catalog id")
    func settingsClearHistoryCancel() {
        ActionEventAssert.recorded("settings.clear-history.cancel")
    }

    @Test("[settings.clear-history.confirm] the control records its catalog id")
    func settingsClearHistoryConfirm() {
        ActionEventAssert.recorded("settings.clear-history.confirm")
    }
}
