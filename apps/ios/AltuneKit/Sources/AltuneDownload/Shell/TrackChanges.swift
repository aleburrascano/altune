@MainActor
struct TrackChanges {
    let parts: SessionParts
    let checks: StatusChecks
    let running: RunningList

    private var hooks: DownloadHooks { parts.hooks }

    func heard(_ news: TrackNews, of attempt: Attempt?, about trackID: TrackID) {
        if news == .completed { hooks.onAudioReplaced(trackID) }
        guard apply(news, of: attempt, about: trackID, from: .sse) else { return }
        if let announced = news.announcedEnd { confirm(announced, of: trackID) }
        checks.trackChanged(trackID)
    }

    func checked(_ report: StatusReport, about trackID: TrackID) {
        guard let news = report.news,
            apply(news, of: report.attempt, about: trackID, from: .poll)
        else { return }
        if news == .completed { hooks.onAudioReplaced(trackID) }
        if case .ended(let end, _) = report { hooks.reporting.onEnding(trackID)(.ended(end)) }
    }

    private func apply(
        _ news: TrackNews, of attempt: Attempt?, about trackID: TrackID, from source: StateSource
    ) -> Bool {
        if news.changesLibrary { parts.refresh.ask() }
        if news.endsRun { running.trackEnding() }
        guard let expected = news.reportedPhase else {
            return show(news, of: attempt, about: trackID)
        }
        let shown = hooks.reporting.onStateChanged(source)
        guard show(news, of: attempt, about: trackID) else { return false }
        shown(expected.isShown(by: parts.store.tracks.row(trackID)?.phase))
        return true
    }

    private func show(
        _ news: TrackNews, of attempt: Attempt?, about trackID: TrackID
    ) -> Bool {
        guard parts.store.send(.news(trackID, news, attempt: attempt)) else { return false }
        running.heard(news, about: trackID)
        return true
    }

    private func confirm(_ announced: EndReport, of trackID: TrackID) {
        let known = hooks.reporting.onEnding(trackID)
        checks.askAboutEnd(of: trackID) { report in
            known(report.end(announced: announced).map(EndNews.ended) ?? .stillRunning)
        }
    }
}
