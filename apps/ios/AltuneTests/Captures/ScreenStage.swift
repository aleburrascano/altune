import SwiftUI
import UIKit

enum Appearance: String, CaseIterable {
    case light
    case dark

    var colorScheme: ColorScheme {
        self == .dark ? .dark : .light
    }

    var interfaceStyle: UIUserInterfaceStyle {
        self == .dark ? .dark : .light
    }
}

enum Settling {
    case still
    case moving
}

struct StageFailure: Error, CustomStringConvertible {
    let description: String
}

@MainActor
enum ScreenStage {
    static let scale: CGFloat = 2

    private static let frameInterval = Duration.milliseconds(100)
    private static let minimumSettle = Duration.milliseconds(500)
    private static let movingSettle = Duration.seconds(1)
    private static let stillPatience = Duration.seconds(6)
    private static let timeout = Duration.seconds(30)
    private static let sceneAttempts = 100
    private static let identicalFrames = 3

    static func render<Content: View>(
        _ content: Content,
        appearance: Appearance,
        settling: Settling = .still,
        until ready: @MainActor () -> Bool = { true }
    ) async throws -> Data {
        let window = try await makeWindow(appearance)
        defer {
            window.isHidden = true
            window.rootViewController = nil
        }
        window.rootViewController = UIHostingController(
            rootView: content.environment(\.colorScheme, appearance.colorScheme))
        window.isHidden = false
        return try await settle(window, settling: settling, until: ready)
    }

    private static func makeWindow(_ appearance: Appearance) async throws -> UIWindow {
        for _ in 0..<sceneAttempts {
            let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            if let scene = scenes.first {
                let window = UIWindow(windowScene: scene)
                window.frame = scene.screen.bounds
                window.windowLevel = UIWindow.Level.alert + 1
                window.overrideUserInterfaceStyle = appearance.interfaceStyle
                window.backgroundColor = .systemBackground
                return window
            }
            try await Task.sleep(for: frameInterval)
        }
        throw StageFailure(description: "the hosted app has no window scene to draw in")
    }

    private static func settle(
        _ window: UIWindow,
        settling: Settling,
        until ready: @MainActor () -> Bool
    ) async throws -> Data {
        let clock = ContinuousClock()
        let started = clock.now
        var previous: Data?
        var identical = 0
        while true {
            try await Task.sleep(for: frameInterval)
            let frame = snapshot(window)
            identical = frame == previous ? identical + 1 : 0
            previous = frame
            let elapsed = clock.now - started
            let isReady = ready()
            switch settling {
            case .still where elapsed >= minimumSettle && isReady && identical >= identicalFrames:
                return frame
            case .still where elapsed >= stillPatience && isReady:
                return frame
            case .moving where elapsed >= movingSettle && isReady:
                return frame
            default:
                break
            }
            if elapsed >= timeout {
                throw StageFailure(description: "the screen was not ready after \(timeout)")
            }
        }
    }

    private static func snapshot(_ window: UIWindow) -> Data {
        let format = UIGraphicsImageRendererFormat()
        format.scale = scale
        format.opaque = true
        let renderer = UIGraphicsImageRenderer(size: window.bounds.size, format: format)
        return renderer.pngData { _ in
            _ = window.drawHierarchy(in: window.bounds, afterScreenUpdates: true)
        }
    }
}
