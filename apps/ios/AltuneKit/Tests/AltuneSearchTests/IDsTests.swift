import AltuneSearch
import Foundation
import Testing

@Suite("An event id is made from a UUID's text", .timeLimit(.minutes(1)))
struct IDsTests {
    @Test("an event id from a UUID holds its text")
    func eventFromUUID() throws {
        let uuid = try #require(UUID(uuidString: "6F9619FF-8B86-D011-B42D-00C04FC964FF"))

        #expect(EventID(uuid).value == "6F9619FF-8B86-D011-B42D-00C04FC964FF")
    }
}
