import Foundation

package enum AcquisitionBudget {
    package static let intervalSeconds: TimeInterval = 5
    package static let budgetSeconds: TimeInterval = 180
    package static let maximumLooks = Int(budgetSeconds / intervalSeconds)

    package static func allows(looks: Int) -> Bool {
        looks < maximumLooks
    }
}
