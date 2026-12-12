import { ImageViewer, type ImageViewerProps } from "../../src/image-viewer.js";

export interface PreviewImageProps extends Pick<ImageViewerProps, "src" | "zoom" | "onZoomChange"> {
    onFitZoom: (zoom: number) => void;
    onLoad: () => void;
    hoverBounds?: ImageViewerProps["viewportBounds"];
}

export function PreviewImage({ onLoad, hoverBounds, ...props }: PreviewImageProps) {
    return <ImageViewer {...props} alt="" appearance="desktop" viewportBounds={hoverBounds} onReady={onLoad} />;
}
