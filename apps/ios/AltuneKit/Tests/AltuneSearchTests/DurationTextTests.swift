import AltuneSearch
import Foundation
import Testing

@Suite("A duration reads as minutes and seconds", .timeLimit(.minutes(1)))
struct DurationTextTests {
    @Test(
        "durations read minutes and seconds",
        arguments: [
            (0, "0:00"), (5, "0:05"), (60, "1:00"), (245, "4:05"), (3599, "59:59"), (-3, "0:00"),
        ]
    )
    func duration(seconds: Int, text: String) {
        #expect(DurationText.minutesAndSeconds(seconds) == text)
    }

    @Test(
        "a duration reads as minutes and two-digit seconds for any length",
        arguments: Seeded.numbers(seed: 60, count: 60, in: -100...20000)
    )
    func durationProperties(seconds: Int) throws {
        let parts = DurationText.minutesAndSeconds(seconds).split(separator: ":")

        try #require(parts.count == 2)
        let minutes = try #require(Int(parts[0]))
        let rest = try #require(Int(parts[1]))
        #expect(parts[1].count == 2)
        #expect(rest < 60)
        #expect(minutes * 60 + rest == max(0, seconds))
    }
}
