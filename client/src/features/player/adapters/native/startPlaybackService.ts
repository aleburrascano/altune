interface StartPlaybackServiceDeps {
  playsThroughTrackPlayer: boolean;
  registerPlaybackService: () => void;
}

export function createStartPlaybackService(deps: StartPlaybackServiceDeps): () => void {
  return () => {
    if (!deps.playsThroughTrackPlayer) return;
    deps.registerPlaybackService();
  };
}
