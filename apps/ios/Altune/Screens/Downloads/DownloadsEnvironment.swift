import AltuneDownload
import SwiftUI

private struct DownloadsKey: EnvironmentKey {
    static var defaultValue: DownloadsService? { nil }
}

extension EnvironmentValues {
    var downloads: DownloadsService? {
        get { self[DownloadsKey.self] }
        set { self[DownloadsKey.self] = newValue }
    }
}
