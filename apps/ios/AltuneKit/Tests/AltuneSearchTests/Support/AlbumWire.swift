import AltuneSearch

enum AlbumWire {
    static let source = HitSource(provider: "youtube", externalID: "MPREb_damn")

    static let damn = """
        {"album":{"title":"DAMN.","artists":["Kendrick Lamar"],"explicit":true,\
        "genres":["Hip-Hop"],"year":2017,"release_type":"album",\
        "image_url":"https://img.altune.test/damn.jpg",\
        "sources":[{"provider":"youtube","external_id":"MPREb_damn",\
        "url":"https://music.youtube.com/browse/MPREb_damn"}],\
        "identity_key":"album-damn","favorite_key":"fav-damn"},\
        "tracks":[{"title":"DNA.","artists":["Kendrick Lamar"],"explicit":true,\
        "duration_seconds":185,"track_number":2,\
        "sources":[{"provider":"youtube","external_id":"dna-1",\
        "url":"https://music.youtube.com/watch?v=dna-1"}],\
        "owned":{"track_id":"u1","status":"ready"}},\
        {"title":"HUMBLE.","artists":["Kendrick Lamar","Guest"],"explicit":false,\
        "duration_seconds":177,"track_number":8,\
        "sources":[{"provider":"deezer","external_id":"humble-dz",\
        "url":"https://deezer.test/humble"},{"provider":"youtube","external_id":"humble-1",\
        "url":"https://music.youtube.com/watch?v=humble-1"}]}]}
        """
}
