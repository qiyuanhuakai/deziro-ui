import { VideoPlayer as SharedVideoPlayer, type VideoPlayerProps } from "../video-player.js";

export type { VideoPlayerLabels } from "../video-player.js";

export function VideoPlayer(props: VideoPlayerProps) {
    return <SharedVideoPlayer autoPlay {...props} />;
}
