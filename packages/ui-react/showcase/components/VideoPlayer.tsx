import { VideoPlayer as SharedVideoPlayer, type VideoPlayerProps } from "../../src/video-player.js";

export type { VideoPlayerLabels } from "../../src/video-player.js";

export function VideoPlayer(props: VideoPlayerProps) {
    return <SharedVideoPlayer autoPlay {...props} />;
}
