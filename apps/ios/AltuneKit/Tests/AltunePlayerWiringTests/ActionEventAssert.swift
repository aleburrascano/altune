import AltuneTelemetry
import Testing

enum ActionEventAssert {
    static func recorded(_ id: String) {
        guard let action = ActionName(rawValue: id) else {
            Issue.record("\(id) is not an action name")
            return
        }
        let event = ClientEvent.buildActionPerformed(action: action)
        #expect(event.type == .actionPerformed, Comment(rawValue: id))
        #expect(event.payload == ["action": .string(id)], Comment(rawValue: id))
    }
}
