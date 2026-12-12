import AltuneTelemetry
import Foundation
import QuartzCore

struct UserDefaultsLifecycleStore: LifecycleStore, @unchecked Sendable {
    static let key = "altune.lifecycle.day"

    let defaults: UserDefaults

    func read() -> String? {
        defaults.string(forKey: Self.key)
    }

    func write(_ text: String) {
        defaults.set(text, forKey: Self.key)
    }
}

enum LifecycleClock {
    static func today(now: Date = Date(), calendar: Calendar = .current) -> String {
        let parts = calendar.dateComponents([.year, .month, .day], from: now)
        return "\(parts.year ?? 0)-\(parts.month ?? 0)-\(parts.day ?? 0)"
    }
}

@MainActor
enum LifecycleLoops {
    static let tickInterval = Duration.seconds(60)
    static let hangProbeInterval = Duration.milliseconds(250)
    static let hangThresholdMs = 250

    static func run(_ lifecycle: AppLifecycle) async {
        async let hangs: Void = watchForHangs(lifecycle)
        async let frames: Void = sampleFrames(lifecycle)
        while !Task.isCancelled {
            try? await Task.sleep(for: tickInterval)
            lifecycle.tick()
            lifecycle.sampleAnimation()
        }
        await hangs
        await frames
    }

    private static func watchForHangs(_ lifecycle: AppLifecycle) async {
        let clock = ContinuousClock()
        while !Task.isCancelled {
            let started = clock.now
            try? await Task.sleep(for: hangProbeInterval)
            let late = (clock.now - started) - hangProbeInterval
            let lateMs =
                Int(late.components.seconds) * 1_000
                + Int(late.components.attoseconds / 1_000_000_000_000_000)
            if lateMs >= hangThresholdMs { lifecycle.hung(forMs: lateMs) }
        }
    }

    private static func sampleFrames(_ lifecycle: AppLifecycle) async {
        let sampler = FrameSampler(lifecycle: lifecycle)
        await sampler.run()
    }
}

@MainActor
private final class FrameSampler: NSObject {
    private let lifecycle: AppLifecycle
    private var link: CADisplayLink?
    private var lastTimestamp: CFTimeInterval?

    init(lifecycle: AppLifecycle) {
        self.lifecycle = lifecycle
    }

    func run() async {
        let link = CADisplayLink(target: self, selector: #selector(frame(_:)))
        link.add(to: .main, forMode: .common)
        self.link = link
        while !Task.isCancelled {
            try? await Task.sleep(for: .seconds(1))
        }
        link.invalidate()
    }

    @objc private func frame(_ link: CADisplayLink) {
        defer { lastTimestamp = link.timestamp }
        guard let last = lastTimestamp else { return }
        let expected = link.targetTimestamp - link.timestamp
        lifecycle.frame(durationMs: (link.timestamp - last) * 1_000, expectedMs: expected * 1_000)
    }
}
