import AltuneSearch
import SwiftUI

struct SearchDestination: View {
    let route: SearchRoute
    let feature: SearchFeature
    let onSearchFor: (String) -> Void

    var body: some View {
        destination.screenView(route.telemetryRoute)
    }

    @ViewBuilder private var destination: some View {
        switch route {
        case .track(let target):
            TrackScreen(target: target, feature: feature, onSearchFor: onSearchFor)
        case .album(let target):
            AlbumScreen(target: target, feature: feature)
        case .artist(let target):
            ArtistScreen(target: target, feature: feature)
        case .unreleased(let target):
            UnreleasedScreen(target: target, feature: feature)
        }
    }
}
