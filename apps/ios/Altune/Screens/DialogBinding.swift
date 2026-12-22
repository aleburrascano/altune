import SwiftUI

extension Binding {
    func shows<Dialog: Equatable & Sendable>(_ dialog: Dialog) -> Binding<Bool>
    where Value == Dialog? {
        Binding<Bool>(
            get: { wrappedValue == dialog },
            set: { isShown in
                if isShown {
                    wrappedValue = dialog
                } else if wrappedValue == dialog {
                    wrappedValue = nil
                }
            })
    }
}
