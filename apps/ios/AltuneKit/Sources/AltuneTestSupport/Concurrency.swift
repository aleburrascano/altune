/// How many calls are running now and the most there ever were at once.
public actor Concurrency {
    public private(set) var current = 0
    public private(set) var highest = 0

    public init() {}

    public func enter() {
        current += 1
        highest = max(highest, current)
    }

    public func leave() {
        current -= 1
    }
}
