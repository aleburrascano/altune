import AltuneStrings
import SwiftUI

struct InterruptedNotice: View {
    @Environment(\.palette) private var palette

    var body: some View {
        Text(Strings.Download.Bar.Interrupted.status)
            .textStyle(.caption)
            .foregroundStyle(palette.textSecondary)
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityIdentifier("downloads-stream-notice")
    }
}
