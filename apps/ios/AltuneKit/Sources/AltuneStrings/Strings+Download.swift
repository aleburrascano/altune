extension Strings {
    public enum Download {}
}

extension Strings.Download {
    public enum Bar {}
    public enum Entry {}
    public enum List {}
    public enum Phase {}
    public enum Retry {}
}

extension Strings.Download.Bar {
    public enum AllFailed {}
    public enum AndFailed {}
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
        "\(summary). Tap to open the downloads list."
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

extension Strings.Download.Entry {
    public enum Untitled {}
}

extension Strings.Download.Entry.Untitled {
    public static let title = "Song"
}

extension Strings.Download.List {
    public enum Close {}
    public enum Idle {}
    public enum Running {}
    public static let title = "Downloads"
}

extension Strings.Download.List.Close {
    public static let action = "Close"
}

extension Strings.Download.List.Idle {
    public static let status = "None in progress"
}

extension Strings.Download.List.Running {
    public static func count(count: Int) -> String {
        "\(count) in progress"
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
    public enum Pending {}
    public enum Untitled {}
    public static let action = "Retry"
    public static func label(title: String) -> String {
        "Retry downloading \(title)"
    }
}

extension Strings.Download.Retry.Pending {
    public static let status = "Retrying…"
}

extension Strings.Download.Retry.Untitled {
    public static let label = "Retry downloading this song"
}
