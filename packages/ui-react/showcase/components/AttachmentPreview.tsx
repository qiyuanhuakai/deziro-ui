import { useMemo } from "react";
import { AttachmentGallery } from "../../src/attachment-gallery.js";
import { attachmentKind, attachmentTiles } from "../../src/attachment-layout.js";
import "../styles/components/attachment-preview.css";

export function AttachmentPreview({ html, names, video = false, fileLabel, expanded = false, compact = false }: {
    html?: string | null; names: string; video?: boolean; fileLabel: string; expanded?: boolean; compact?: boolean;
}) {
    const attachments = useMemo(() => attachmentTiles(html, names).map(file =>
        !expanded && (video || attachmentKind(file.name) === "video") ? { ...file, src: null } : file
    ), [html, names, video, expanded]);
    return <AttachmentGallery attachments={attachments} label={fileLabel + " × " + attachments.length}
        expanded={expanded} compact={compact} className="legacy-attachment-gallery" thumbnailClassName="image-preview" />;
}
