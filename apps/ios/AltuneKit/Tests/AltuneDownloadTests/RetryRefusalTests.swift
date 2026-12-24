import AltuneDownload
import AltuneShared
import AltuneTestCases
import Testing

private struct CodeFile: Decodable {
    struct Code: Decodable {
        let name: String
        let code: String?
        let kind: KindShape
        let refusal: RefusalShape

        var error: RetryError {
            switch kind {
            case .offline: .offline
            case .noAnswer: .noAnswer
            case .unauthorized: .answered(code: code, kind: .unauthorized)
            case .notFound: .answered(code: code, kind: .notFound)
            case .rateLimited: .answered(code: code, kind: .rateLimited)
            case .timeout: .answered(code: code, kind: .timeout)
            case .conflict: .answered(code: code, kind: .conflict)
            case .rejected: .answered(code: code, kind: .rejected)
            case .server: .answered(code: code, kind: .server)
            }
        }
    }

    enum KindShape: String, Decodable {
        case unauthorized, timeout, conflict, rejected, server, offline
        case notFound = "not-found"
        case rateLimited = "rate-limited"
        case noAnswer = "no-answer"
    }

    struct Words: Decodable {
        let refusal: RefusalShape
        let words: String
    }

    let cases: [Code]
    let words: [Words]
}

@Suite(.timeLimit(.minutes(1)))
struct RetryRefusalTests {
    @Test("every shared code and kind of answer names the same refusal")
    func codes() throws {
        let file = try TestCases.decode(CodeFile.self, at: "download/refusal-codes.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            #expect(RetryRefusal(test.error) == test.refusal.parsed, "\(test.name)")
        }
    }

    @Test("every refusal has the words both apps share")
    func words() throws {
        let file = try TestCases.decode(CodeFile.self, at: "download/refusal-codes.json")
        #expect(Set(file.words.map(\.refusal.parsed)) == Set(RetryRefusal.allCases))
        for test in file.words {
            #expect(test.refusal.parsed.text == test.words)
        }
    }
}
