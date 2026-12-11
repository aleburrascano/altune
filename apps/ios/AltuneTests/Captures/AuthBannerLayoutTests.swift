import AltuneAuth
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class AuthBannerLayoutTests: XCTestCase {
    private static let maximumBannerHeight: CGFloat = 200
    private static let screen = CGSize(width: 393, height: 852)

    func testTheSentNoticeIsAsTallAsItsTextNotAsTallAsTheScreen() {
        let banner = AuthBanner(tone: .info, text: AccountFormText.recoverySent)
            .environment(\.palette, .light)
        let fitted = UIHostingController(rootView: banner).sizeThatFits(in: Self.screen)

        XCTAssertLessThan(fitted.height, Self.maximumBannerHeight)
    }
}
