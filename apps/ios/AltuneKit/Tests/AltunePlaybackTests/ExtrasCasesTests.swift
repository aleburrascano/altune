import AltunePlayback
import AltuneTestCases
import Foundation
import Testing

private struct SleepFile: Decodable {
    struct Options: Decodable {
        let rates: [Double]
        let sleepMinutes: [Int]
    }

    struct Row: Decodable {
        let name: String
        let remainingMs: Int
        let expect: Int
    }

    let options: Options
    let minutesLeft: [Row]
    let nextCheckMs: [Row]
}

private struct LyricsFile: Decodable {
    struct ActiveLine: Decodable {
        let name: String
        let lines: [Int]
        let positionMs: Int?
        let expect: Int
    }

    struct View: Decodable {
        let name: String
        let loading: Bool
        let failed: Bool
        let synced: Int
        let plain: String
        let expect: String
    }

    let activeLine: [ActiveLine]
    let view: [View]
}

@Suite(.timeLimit(.minutes(1)))
struct ExtrasCasesTests {
    private func sleep() throws -> SleepFile {
        try TestCases.decode(SleepFile.self, at: "playback/extras/sleep-timer.json")
    }

    @Test("the extras directory holds the lyrics and sleep timer files")
    func files() throws {
        #expect(
            try TestCases.jsonPaths(in: "playback/extras") == [
                "playback/extras/lyrics.json", "playback/extras/sleep-timer.json",
            ])
    }

    @Test("the app offers the speeds and sleep lengths every client offers")
    func options() throws {
        let options = try sleep().options
        #expect(PlaybackRate.options == options.rates)
        #expect(SleepRules.minuteOptions == options.sleepMinutes)
    }

    @Test("every shared minutes-left case counts the same")
    func minutesLeft() throws {
        for row in try sleep().minutesLeft {
            let left = SleepRules.minutesLeft(remainingMs: row.remainingMs)
            #expect(left == row.expect, "\(row.name)")
        }
    }

    @Test("every shared next-check case waits the same")
    func nextCheck() throws {
        for row in try sleep().nextCheckMs {
            let wait = SleepRules.nextCheckMs(remainingMs: row.remainingMs)
            #expect(wait == row.expect, "\(row.name)")
        }
    }

    @Test("every shared active-line case finds the same line")
    func activeLine() throws {
        let file = try TestCases.decode(LyricsFile.self, at: "playback/extras/lyrics.json")
        #expect(!file.activeLine.isEmpty)
        for row in file.activeLine {
            let lines = row.lines.map { SyncedLine(line: "la", milliseconds: $0) }
            #expect(
                LyricsRules.activeLine(in: lines, positionMs: row.positionMs) == row.expect,
                "\(row.name)")
        }
    }

    @Test("every shared view case picks the same view")
    func view() throws {
        let file = try TestCases.decode(LyricsFile.self, at: "playback/extras/lyrics.json")
        #expect(!file.view.isEmpty)
        for row in file.view {
            let line = SyncedLine(line: "la", milliseconds: 0)
            let lyrics = Lyrics(
                plain: row.plain,
                syncedLines: Array(repeating: line, count: row.synced),
                writers: [], copyright: "")
            let view = LyricsRules.view(loading: row.loading, failed: row.failed, lyrics: lyrics)
            #expect("\(view)" == row.expect, "\(row.name)")
        }
    }
}

@Suite(.timeLimit(.minutes(1)))
struct ExtrasRulesTests {
    @Test("a speed is offered or not, and is written with a times sign")
    func rate() {
        #expect(PlaybackRate.isOffered(1.5))
        #expect(!PlaybackRate.isOffered(3))
        #expect(!PlaybackRate.isOffered(.nan))
        #expect(PlaybackRate.label(1.5) == "1.5×")
        #expect(PlaybackRate.label(1) == "1×")
        #expect(PlaybackRate.label(0.75) == "0.75×")
    }

    @Test("volume is held between 0 and 1, and not a number is silent")
    func volume() {
        #expect(PlaybackVolume.clamped(0.4) == 0.4)
        #expect(PlaybackVolume.clamped(7) == 1)
        #expect(PlaybackVolume.clamped(-2) == 0)
        #expect(PlaybackVolume.clamped(.nan) == 0)
        #expect(PlaybackVolume.label(0.456) == "46%")
    }

    @Test("the sleep subtitle says how long is left")
    func subtitle() {
        #expect(SleepRules.subtitle(minutesLeft: 12) == "Pausing in 12 min")
        #expect(SleepRules.subtitle(minutesLeft: nil) == nil)
        #expect(SleepRules.hasElapsed(remainingMs: 0))
        #expect(!SleepRules.hasElapsed(remainingMs: 1))
    }

    @Test("an empty line is an instrumental break")
    func instrumental() {
        let line = SyncedLine(line: "", milliseconds: 0)
        #expect(line.text == "♪")
        #expect(line.accessibilityLabel == "Instrumental")
        #expect(SyncedLine(line: "la", milliseconds: 0).text == "la")
    }
}
