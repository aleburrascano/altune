extension Task where Failure == Never {
    @discardableResult
    package func finished() async -> Success {
        await withTaskCancellationHandler {
            await value
        } onCancel: {
            cancel()
        }
    }
}
