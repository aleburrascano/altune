import AltuneStrings
import SwiftUI

struct CheckEmailView: View {
    let tagline: String?
    let message: String
    let onBack: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        AuthHeroLayout(tagline: tagline) {
            Text(Strings.Account.CheckEmail.title)
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .accessibilityAddTraits(.isHeader)
            AuthBanner(tone: .info, text: message)
            AuthLinkRow(action: Strings.Account.BackToSignIn.action, onTap: onBack)
        }
    }
}
