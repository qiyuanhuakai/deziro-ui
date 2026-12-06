// SPDX-License-Identifier: GPL-3.0-only
import { File, FileText, FileArchive, FileCode, FileSpreadsheet, FileChartColumn, Image as ImageIcon, Video, Music } from "lucide-react";
import { useLayoutEffect, useRef, useState } from "react";
import { attachmentKind, attachmentLayout, type AttachmentTile } from "./attachment-gallery-layout.js";
import "./styles/components/attachment-gallery.css";

function FileIcon({ name }: { name: string }) {
  const Icon = ({
    image: ImageIcon, video: Video, audio: Music, archive: FileArchive, code: FileCode,
    spreadsheet: FileSpreadsheet, presentation: FileChartColumn, document: FileText,
  } as Record<string, typeof File>)[attachmentKind(name)] ?? File;
  return <Icon size={16} aria-hidden="true" />;
}

export interface AttachmentGalleryProps {
  attachments: readonly AttachmentTile[];
  label: string;
  expanded?: boolean;
  compact?: boolean;
  className?: string;
  thumbnailClassName?: string;
}

export function AttachmentGallery({
  attachments, label, expanded = false, compact = false, className, thumbnailClassName,
}: AttachmentGalleryProps) {
  const container = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(320);
  useLayoutEffect(() => {
    const element = container.current;
    if (!element) return;
    const update = () => setWidth(element.clientWidth);
    update();
    const observer = new ResizeObserver(update);
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  const layout = attachmentLayout(attachments, width, expanded, compact);
  const ellipsis = layout.omitted > 0
    ? <span className="attachment-ellipsis" title={`+${layout.omitted}`}>…</span>
    : null;
  const galleryClass = [
    "attachment-gallery", "deziro-attachment-gallery", expanded && "attachment-expanded", className,
  ].filter(Boolean).join(" ");
  return <div ref={container} role="group" aria-label={label} data-columns={layout.columns}
    data-compact={compact && !expanded || undefined} className={galleryClass}>
    <div data-last-span={layout.lastSpan} className={`attachment-items${layout.media ? " attachment-media" : ""}`}>
      {layout.visible.map((file, index) => <figure className="attachment-tile" key={`${index}:${file.name}`} title={file.name}>
        {file.src && <img className={expanded ? "attachment-expanded-image" : thumbnailClassName ?? "deziro-attachment-thumbnail"}
          src={file.src} alt={file.name} loading={expanded ? "eager" : "lazy"} draggable={false} />}
        {(!file.src || expanded) && <figcaption><FileIcon name={file.name} /><span>{file.name}</span></figcaption>}
      </figure>)}
      {!layout.media && ellipsis}
    </div>
    {layout.media && (layout.names.length > 0 || layout.omitted > 0) && <div className="attachment-overflow">
      {layout.names.map((file, index) => <span className="attachment-name" key={`${index}:${file.name}`} title={file.name}>
        <FileIcon name={file.name} /><span>{file.name}</span>
      </span>)}
      {ellipsis}
    </div>}
  </div>;
}
