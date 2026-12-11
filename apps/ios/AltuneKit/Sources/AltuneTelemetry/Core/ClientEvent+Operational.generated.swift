extension ClientEvent {
    public static func buildClientError(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .clientError, payload: payload)
    }

    public static func buildScreenView(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .screenView, payload: payload)
    }

    public static func buildPlayStart(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .playStart, payload: payload)
    }
}
