import AltuneLibrary
import AltuneSearch
import SwiftUI

struct SearchDestination: View {
    let route: SearchRoute
    let feature: SearchFeature
    let library: LibraryFeature
    let onOpen: (DetailTarget) -> Void

    var body: some View {
        destination.screenView(route.telemetryRoute)
    }

    @ViewBuilder private var destination: some View {
        switch route {
        case .track(let target):
            TrackScreen(target: target, feature: feature)
        case .album(let target):
            AlbumScreen(target: target, feature: feature)
        case .artist(let target):
            ArtistScreen(target: target, feature: feature)
        case .unreleased(let target):
            UnreleasedScreen(target: target, feature: feature)
        case .featuring(let artist):
            FeaturingScreen(artist: artist, feature: library, search: feature, onOpen: onOpen)
        }
    }
}
