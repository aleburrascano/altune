extension ClientEvent {
    public static func buildActionPerformed(
        action: ActionName
    ) -> ClientEvent {
        ClientEvent(
            type: .actionPerformed,
            payload: EventPayload.object([
                "action": action.json
            ])
        )
    }
}
