import { type ReactNode, type RefObject } from 'react';
import { X } from 'lucide-react';
import { DialogActions, DialogView } from '../../src/dialog.js';

export interface TagDialogProps {
    title: string;
    closeLabel: string;
    busy: boolean;
    onClose: () => void;
    children: ReactNode;
    wide?: boolean;
    initialFocus?: RefObject<HTMLElement | null>;
}

export interface TagConfirmationProps extends Pick<TagDialogProps, 'title' | 'closeLabel' | 'busy' | 'onClose'> {
    message: string;
    cancelLabel: string;
    confirmLabel: string;
    onConfirm: () => void;
    error?: string | null;
}

export function TagConfirmation({ message, cancelLabel, confirmLabel, onConfirm, error, ...dialog }: TagConfirmationProps) {
    return <TagDialog {...dialog}>
        <form onSubmit={event => { event.preventDefault(); if (!dialog.busy) onConfirm(); }}>
            <p className="confirm-dialog-message">{message}</p>
            {error && <p className="tag-manager-dialog-error" role="alert">{error}</p>}
            <DialogActions cancelLabel={cancelLabel} confirmLabel={confirmLabel} busy={dialog.busy} onCancel={dialog.onClose}
                submit classes={{ root: 'confirm-dialog-buttons', cancel: 'confirm-dialog-button', confirm: 'confirm-dialog-button primary' }} />
        </form>
    </TagDialog>;
}

export function TagDialog({ title, closeLabel, busy, onClose, children, wide = false, initialFocus }: TagDialogProps) {
    return (
        <DialogView className={`confirm-dialog tag-manager-dialog${wide ? ' tag-manager-dialog--wide' : ''}`}
            initialFocus={initialFocus} busy={busy} onDismiss={onClose}>
            {titleId => <><div className="tag-manager-dialog-heading">
                <h2 className="confirm-dialog-title" id={titleId}>{title}</h2>
                <button type="button" className="btn-icon" onClick={onClose} disabled={busy}
                    aria-label={closeLabel} title={closeLabel}><X size={18} /></button>
            </div>{children}</>}
        </DialogView>
    );
}
