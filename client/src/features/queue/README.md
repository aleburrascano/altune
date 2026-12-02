`queue` owns what the play queue holds and in which order it plays.

## Must not

- Start or stop audio itself: the player owns the engines, and the queue only asks it through `QueueTransport`, so either can change alone.
- Draw the order from anything but the injected `Random`: a shuffle that reads `Math.random` cannot be tested, and its order would differ between runs.
- Check whether a track is playable: that rule lives once in `@shared/catalog`, and a second copy would let the queue hold tracks the player rejects.
