import { useState, type ReactNode } from "react";
import { ChevronDown, ChevronRight } from "lucide-react";
import { DisclosureView } from "../../src/sections.js";

export default function SettingsDisclosure({ title, className = "", children }: {
    readonly title: string;
    readonly className?: string;
    readonly children: ReactNode;
}) {
    const [open, setOpen] = useState(false);
    return <DisclosureView label={title} open={open} onOpenChange={setOpen} className={`settings-disclosure ${className}`}
        renderTrigger={button => <button {...button} className="settings-disclosure-toggle">
            <span className="btn-icon settings-disclosure-chevron" aria-hidden="true">{open ? <ChevronDown size={14} /> : <ChevronRight size={14} />}</span>
            <span className="item-label">{title}</span>
        </button>}>
        {children}
    </DisclosureView>;
}
