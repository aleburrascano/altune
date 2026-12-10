import SwiftUI

struct CheckEmailView: View {
    let tagline: String?
    let message: String
    let onBack: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        AuthHeroLayout(tagline: tagline) {
            Text("Check your email")
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .accessibilityAddTraits(.isHeader)
            AuthBanner(tone: .info, text: message)
            AuthLinkRow(action: "Back to sign in", onTap: onBack)
        }
    }
}
