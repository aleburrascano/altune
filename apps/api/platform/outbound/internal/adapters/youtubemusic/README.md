`youtubemusic` holds what every caller of YouTube Music's InnerTube API shares: the request shape and one call budget across processes.

## Must not

- Fail open: with Redis down, or a zero interval or cooldown, a call is refused, since every process calling at once could get the server's address blocked.
- Reserve a slot it cannot use: a call whose deadline leaves less than 3 s after its wait is refused without taking a slot.
