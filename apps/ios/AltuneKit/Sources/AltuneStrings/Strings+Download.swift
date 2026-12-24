extension Strings {
    public enum Download {}
}

extension Strings.Download {
    public enum Bar {}
    public enum Dismiss {}
    public enum Entry {}
    public enum Failure {}
    public enum List {}
    public enum Phase {}
    public enum Retry {}
}

extension Strings.Download.Bar {
    public enum AllFailed {}
    public enum AndFailed {}
    public enum AtLeast {}
    public enum Done {}
    public enum Interrupted {}
    public enum Many {}
    public enum One {}
    public enum Open {}
    public enum Summary {}
    public enum Unnamed {}
}

extension Strings.Download.Bar.AllFailed {
    public static func title(count: Int) -> String {
        "\(count) failed"
    }
}

extension Strings.Download.Bar.AndFailed {
    public static func title(summary: String, count: Int) -> String {
        "\(summary), \(count) failed"
    }
}

extension Strings.Download.Bar.AtLeast {
    public static func title(count: Int) -> String {
        "Downloading \(count)+ songs"
    }
}

extension Strings.Download.Bar.Done {
    public static let title = "Done"
}

extension Strings.Download.Bar.Interrupted {
    public static let status = "Live download updates are interrupted. Reconnecting…"
}

extension Strings.Download.Bar.Many {
    public static func title(count: Int) -> String {
        count == 1 ? "Downloading \(count) song" : "Downloading \(count) songs"
    }
}

extension Strings.Download.Bar.One {
    public static func title(title: String) -> String {
        "Downloading \"\(title)\""
    }
}

extension Strings.Download.Bar.Open {
    public static func label(summary: String) -> String {
        "\(summary) Tap to open the downloads list."
    }
}

extension Strings.Download.Bar.Summary {
    public static func label(heading: String, phase: String) -> String {
        "\(heading). \(phase)"
    }
}

extension Strings.Download.Bar.Unnamed {
    public static let title = "Downloading \"song\""
}

extension Strings.Download.Dismiss {
    public enum Untitled {}
    public static func label(title: String) -> String {
        "Dismiss \(title)"
    }
}

extension Strings.Download.Dismiss.Untitled {
    public static let label = "Dismiss this song"
}

extension Strings.Download.Entry {
    public enum Untitled {}
}

extension Strings.Download.Entry.Untitled {
    public static let title = "Song"
}

extension Strings.Download.Failure {
    public enum Cancelled {}
    public enum DownloadFailed {}
    public enum Generic {}
    public enum NoMatch {}
    public enum Refused {}
    public enum Replace {}
    public enum SourceUnavailable {}
    public enum StorageFailed {}
}

extension Strings.Download.Failure.Cancelled {
    public static let status = "The download was cancelled. Try again to get it."
}

extension Strings.Download.Failure.DownloadFailed {
    public static let status = "The download failed. Try again."
}

extension Strings.Download.Failure.Generic {
    public static let status = "Couldn't get this song. Try again."
}

extension Strings.Download.Failure.NoMatch {
    public static let status = "Couldn't find this song. Try another version of it."
}

extension Strings.Download.Failure.Refused {
    public static let status = "Too busy to get this song. Try again."
}

extension Strings.Download.Failure.Replace {
    public static let status = "Couldn't replace the audio. The old audio still plays."
}

extension Strings.Download.Failure.SourceUnavailable {
    public static let status = "Couldn't reach the music service. Try again."
}

extension Strings.Download.Failure.StorageFailed {
    public static let status = "Couldn't save this song. Try again."
}

extension Strings.Download.List {
    public enum ClearFailed {}
    public enum Close {}
    public enum Idle {}
    public enum More {}
    public enum Running {}
    public enum RunningAtLeast {}
    public static let title = "Downloads"
}

extension Strings.Download.List.ClearFailed {
    public static let action = "Clear failed"
}

extension Strings.Download.List.Close {
    public static let action = "Close"
}

extension Strings.Download.List.Idle {
    public static let status = "None in progress"
}

extension Strings.Download.List.More {
    public static func status(count: Int) -> String {
        count == 1
            ? "Showing \(count) download. The rest appear as it finishes."
            : "Showing \(count) downloads. The rest appear as these finish."
    }
}

extension Strings.Download.List.Running {
    public static func count(count: Int) -> String {
        "\(count) in progress"
    }
}

extension Strings.Download.List.RunningAtLeast {
    public static func count(count: Int) -> String {
        "\(count)+ in progress"
    }
}

extension Strings.Download.Phase {
    public enum Done {}
    public enum Downloading {}
    public enum Failed {}
    public enum Finding {}
    public enum Finishing {}
}

extension Strings.Download.Phase.Done {
    public static let status = "Done"
}

extension Strings.Download.Phase.Downloading {
    public static let status = "Downloading…"
}

extension Strings.Download.Phase.Failed {
    public static let status = "Failed"
}

extension Strings.Download.Phase.Finding {
    public static let status = "Finding source…"
}

extension Strings.Download.Phase.Finishing {
    public static let status = "Finishing up…"
}

extension Strings.Download.Retry {
    public enum AlreadyRunning {}
    public enum CoolingDown {}
    public enum Gone {}
    public enum Named {}
    public enum NotFailed {}
    public enum Offline {}
    public enum Paused {}
    public enum Pending {}
    public enum RateLimited {}
    public enum Server {}
    public enum SignedOut {}
    public enum Timeout {}
    public enum Unavailable {}
    public enum Untitled {}
    public static let action = "Retry"
    public static func failed(reason: String) -> String {
        "Couldn't retry the download. \(reason) Try again."
    }
    public static func label(title: String) -> String {
        "Retry downloading \(title)"
    }
}

extension Strings.Download.Retry.AlreadyRunning {
    public static let failed =
        "This song is already downloading. You can follow it in your downloads."
}

extension Strings.Download.Retry.CoolingDown {
    public static let failed = "This song was tried a moment ago. Wait a little, then retry."
}

extension Strings.Download.Retry.Gone {
    public static let failed = "This song is no longer in your library. Save it again to get it."
}

extension Strings.Download.Retry.Named {
    public static func failed(title: String, reason: String) -> String {
        "\(title): \(reason)"
    }
}

extension Strings.Download.Retry.NotFailed {
    public static let failed =
        "This song is no longer marked as failed, so there is nothing to retry."
}

extension Strings.Download.Retry.Offline {
    public static let failed = """
        You seem to be offline, so the retry may not have been sent. Check the connection, then \
        retry.
        """
}

extension Strings.Download.Retry.Paused {
    public static let failed = "Downloads are paused right now. Retry later."
}

extension Strings.Download.Retry.Pending {
    public static let status = "Retrying…"
}

extension Strings.Download.Retry.RateLimited {
    public static let failed = "Too many retries just now. Wait a moment, then retry."
}

extension Strings.Download.Retry.Server {
    public static let failed = "Something went wrong on our side. Retry in a moment."
}

extension Strings.Download.Retry.SignedOut {
    public static let failed = "Your session has ended. Sign in again, then retry."
}

extension Strings.Download.Retry.Timeout {
    public static let failed = """
        That took too long, so the retry may or may not have started. Check your downloads before \
        you retry again.
        """
}

extension Strings.Download.Retry.Unavailable {
    public static let failed = "The service is unavailable right now. Retry in a moment."
}

extension Strings.Download.Retry.Untitled {
    public static let label = "Retry downloading this song"
}
