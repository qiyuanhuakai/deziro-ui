import { StrictMode, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { OverlayHost } from "@deziro/ui-react/theme";
import { AnchoredMenu, Button, DialogActions, DialogView, Field, FieldView, SearchInput } from "@deziro/ui-react/controls";
import {
  AttachmentGallery, BatchToolbar, CharacterGrid, ChoiceButtons, FieldGroup, FilterGroup, Header, ImageViewer, InlineConfirmation, ProgressToastStack,
  SearchField, SelectableRow, StatusActions, ToastStack, ViewerAction, ViewerMagnification, ViewerPercentage, ViewerToolbar,
  VideoPlayer, VirtualPicker, type ProgressToastItem, type ViewerZoom,
} from "@deziro/ui-react/patterns";
import { TextField } from "@deziro/ui-react/components/TextField";
import { BackupActions, BackupDialog } from "@deziro/ui-react/components/BackupDialog";
import ConfirmDialog from "@deziro/ui-react/components/ConfirmDialog";
import { TagDialog } from "@deziro/ui-react/components/TagDialog";
import { SettingsSectionCard } from "@deziro/ui-react/components/SettingsSectionCard";
import "@deziro/ui-react/styles/core.css";
import "@deziro/ui-react/styles/components/modal.css";
import "@deziro/ui-react/styles/components/data-settings.css";
import "@deziro/ui-react/styles/components/tags.css";
import "@deziro/ui-react/styles/components/settings.css";

function ProjectEditor() {
  const [name, setName] = useState("Orchard");
  const [saved, setSaved] = useState("");
  return <form onSubmit={event => { event.preventDefault(); setSaved(name); }}>
    <FieldGroup label="Project">
      <Field label="Project name" description="Shown in the project list." value={name}
        onChange={event => setName(event.currentTarget.value)} />
      <Button onClick={() => setName("Orchard")}>Reset name</Button>
      <Button type="submit" tone="primary">Save project</Button>
      <Button busy>Uploading project</Button>
    </FieldGroup>
    <TextField aria-label="Legacy field" defaultValue="Compatibility sample" />
    <output aria-label="Saved project">{saved}</output>
  </form>;
}

function ProjectHeader() {
  const [archived, setArchived] = useState(false);
  return <Header aria-label="Workspace" heading={<strong>Orchard</strong>}
    leading={<Button onClick={() => setArchived(false)}>Back to projects</Button>}
    actions={<Button aria-pressed={archived} onClick={() => setArchived(value => !value)}>Archive project</Button>}
    rowAttributes={{ "data-workspace-header": "toolbar" }}>
    <output aria-label="Project state">{archived ? "Archived" : "Active"}</output>
  </Header>;
}

function DocumentSearch() {
  const [query, setQuery] = useState("");
  const [open, setOpen] = useState(false);
  const [format, setFormat] = useState<string | null>(null);
  return <section aria-label="Documents">
    <SearchField label="Find a document" query={query} onQueryChange={setQuery}
      suggestions={{ open: open && query.toLowerCase().startsWith("or"), onOpenChange: setOpen,
        render: ({ id, close }) => <div id={id} role="listbox" aria-label="Matching documents">
          <button type="button" role="option" aria-selected={false} onClick={() => {
            setQuery("Orchard map");
            close();
          }}>Orchard map</button>
        </div>,
      }} />
    <FilterGroup label="Document format" selected={format} onSelectionChange={setFormat}
      options={[{ id: "pdf", label: "PDF" }, { id: "svg", label: "Drawing" }]} />
  </section>;
}

function CompatibilityDialogs() {
  const [panel, setPanel] = useState<"backup" | "tags" | "confirm" | null>(null);
  const [busy, setBusy] = useState(false);
  const [tag, setTag] = useState("Original");
  const [confirmed, setConfirmed] = useState(0);
  const first = useRef<HTMLInputElement>(null);
  const close = () => setPanel(null);
  return <section aria-label="Compatibility dialogs">
    <button type="button" onClick={() => setPanel("backup")}>Open backup</button>
    <button type="button" onClick={() => setPanel("tags")}>Open tag editor</button>
    <button type="button" onClick={() => setPanel("confirm")}>Open confirmation</button>
    <output aria-label="Confirmations">{confirmed}</output>
    {panel === "backup" && <BackupDialog title="Export workspace" busy={busy} onClose={close}
      footer={<BackupActions cancel="Cancel export" submit="Export" busy={busy} onCancel={close} onSubmit={close} />}>
      <button type="button" onClick={() => setBusy(value => !value)}>{busy ? "Finish export" : "Start export"}</button>
    </BackupDialog>}
    {panel === "tags" && <TagDialog title="Edit tag" closeLabel="Close tag editor" busy={false} onClose={close} initialFocus={first}>
      <input aria-label="Tag name" ref={first} value={tag} onChange={event => setTag(event.currentTarget.value)} />
    </TagDialog>}
    <ConfirmDialog open={panel === "confirm"} title="Clear workspace" message="Remove all drafts?" cancelLabel="Cancel clear"
      confirmLabel="Clear" onClose={close} onConfirm={() => { setConfirmed(value => value + 1); close(); }} />
  </section>;
}

function RevisionDialog() {
  const [open, setOpen] = useState(false);
  const [reviewing, setReviewing] = useState(false);
  const [name, setName] = useState("");
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState("");
  const field = useRef<HTMLInputElement>(null);
  const reviewClose = useRef<HTMLButtonElement>(null);
  const dismiss = () => setOpen(false);
  return <section aria-label="File revisions">
    <Button onClick={() => setOpen(true)}>Add revision</Button>
    <output aria-label="Saved revision">{saved}</output>
    {open && <DialogView busy={saving} dismissOnBackdrop onDismiss={dismiss} initialFocus={field}>
      {titleId => <form onSubmit={event => {
        event.preventDefault();
        if (name.trim() && !saving) setSaving(true);
      }}>
        <h2 id={titleId}>Name the revision</h2>
        <FieldView label="Revision name" ref={field} readOnly={saving}
          classes={{ root: "deziro-field", input: "deziro-field-input", error: "deziro-field-error" }}
          value={name} onChange={event => setName(event.currentTarget.value)}
          action={<Button disabled={saving} onClick={() => setName("Orchard draft")}>Use draft name</Button>} />
        <Button type="button" disabled={saving} onClick={() => setReviewing(true)}>Review revision limits</Button>
        {reviewing && <DialogView scoped onDismiss={() => setReviewing(false)} initialFocus={reviewClose}>
          {reviewTitle => <div className="deziro-dialog-content">
            <h2 id={reviewTitle}>Revision limits</h2>
            <Button type="button" ref={reviewClose} onClick={() => setReviewing(false)}>Close revision limits</Button>
          </div>}
        </DialogView>}
        <DialogActions cancelLabel="Discard revision" confirmLabel="Save revision" busy={saving} submit
          confirmDisabled={!name.trim()} onCancel={dismiss} />
        {saving && <Button onClick={() => { setSaving(false); setSaved(name); dismiss(); }}>Finish saving revision</Button>}
      </form>}
    </DialogView>}
  </section>;
}

function SavedFilters() {
  const [asking, setAsking] = useState(false);
  const [removed, setRemoved] = useState(false);
  return <section aria-label="Saved filters">
    <p>{removed ? "Filter removed" : "Reviewed documents"}</p>
    {!removed && <InlineConfirmation open={asking} label="Remove filter"
      prompt="The documents are kept." triggerLabel="Delete filter" cancelLabel="Keep filter" confirmLabel="Delete filter"
      onRequest={() => setAsking(true)} onCancel={() => setAsking(false)} onConfirm={() => setRemoved(true)} />}
    <button type="button">Add a filter</button>
  </section>;
}

function BlueprintViewer() {
  const [grid, setGrid] = useState(false);
  const [ink, setInk] = useState(60);
  const [zoom, setZoom] = useState<ViewerZoom>("fit");
  return <ViewerToolbar label="Blueprint" actions={<ViewerAction label="Show grid" pressed={grid}
    onClick={() => setGrid(value => !value)}>Grid</ViewerAction>}>
    <ViewerPercentage label="Ink density" value={ink} onChange={setInk} />
    <ViewerMagnification label="Magnification" labels={{ decrease: "Reduce", increase: "Enlarge",
      fit: "Fit drawing", fitValue: "Fit", actual: "Actual drawing size" }} value={zoom} fitScale={0.6} onChange={setZoom} />
  </ViewerToolbar>;
}

function BlueprintSelection() {
  const [selected, setSelected] = useState(false);
  const [archived, setArchived] = useState(false);
  const [opened, setOpened] = useState(false);
  return <section aria-label="Drawing selection">
    <BatchToolbar count={selected ? "One selected" : "None selected"}
      leading={<Button aria-pressed={selected} onClick={() => setSelected(value => !value)}>Select all drawings</Button>}>
      <Button disabled={!selected} onClick={() => setArchived(true)}>Archive drawings</Button>
    </BatchToolbar>
    <SelectableRow aria-label="Map drawing" selection={{
      label: "Select map", checked: selected, onToggle: () => setSelected(value => !value),
    }}><button type="button" onClick={() => setOpened(true)}>Open map</button><span>Map drawing text</span></SelectableRow>
    <SelectableRow aria-label="Locked drawing" selection={{
      label: "Select locked drawing", checked: false, disabled: true, onToggle: () => setOpened(true),
    }}>Locked drawing text</SelectableRow>
    <output aria-label="Archive state">{archived ? "Archived" : "Active"}</output>
    <output aria-label="Open state">{opened ? "Opened" : "Closed"}</output>
  </section>;
}

const libraryFiles = Array.from({ length: 1200 }, (_, index) => ({
  id: String(index + 1), label: `Blueprint ${String(index + 1).padStart(4, "0")}`,
}));

function BlueprintLibrary() {
  const [open, setOpen] = useState(false);
  const [menu, setMenu] = useState(false);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState("");
  const [lastAction, setLastAction] = useState("");
  const [symbol, setSymbol] = useState("");
  const [additionalSymbols, setAdditionalSymbols] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const menuButton = useRef<HTMLButtonElement>(null);
  return <section aria-label="Blueprint library">
    <AttachmentGallery label="Site plan files" attachments={[
      { name: "Survey.png", src: "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aUioAAAAASUVORK5CYII=" },
      { name: "Site plan.pdf", src: null },
    ]} />
    <CharacterGrid groups={[{ name: "Drawing annotations", characters: [
      { value: "∅", name: "Diameter" },
      ...(additionalSymbols ? [{ value: "↯", name: "Electrical symbol" }] : []),
    ] }]} empty="No annotation symbols" onSelect={setSymbol}
      onLoadMore={additionalSymbols ? undefined : () => setAdditionalSymbols(true)}
      getPreview={value => value === "↯" ? { type: "code", code: "U+21AF" } : undefined} />
    <output aria-label="Annotation symbol">{symbol}</output>
    <button type="button" ref={trigger} aria-haspopup="dialog" aria-expanded={open} onClick={() => setOpen(value => !value)}>Choose drawing</button>
    {open && <VirtualPicker label="Search drawings" listLabel="Drawings" trigger={trigger} query={query}
      items={libraryFiles.filter(item => item.label.toLowerCase().includes(query.toLowerCase()))} selected={selected}
      rowHeight={32} visibleRows={5} empty={<span role="status">No drawings</span>}
      renderInput={input => <SearchInput {...input} />}
      renderOption={item => <span style={{ display: "block", height: 26 }}>{item.label}</span>}
      onQueryChange={setQuery} onDismiss={() => setOpen(false)} onChoose={item => setSelected(item.id)} />}
    <button type="button" id="blueprint-actions-trigger" ref={menuButton} aria-expanded={menu}
      aria-haspopup="menu" onClick={() => setMenu(value => !value)}>Blueprint actions</button>
    {menu && menuButton.current && <AnchoredMenu label="Blueprint actions" anchor={menuButton.current} align="end"
      options={[
        { id: "pending", label: "Pending work", disabled: true },
        { id: "scan", label: "Scan drawing", icon: <span>+</span> },
        { id: "export", label: "Export drawing", separatorBefore: true },
      ]} onDismiss={() => setMenu(false)} onPick={setLastAction} />}
    <output aria-label="Drawing number">{selected}</output>
    <output aria-label="Drawing action">{lastAction}</output>
  </section>;
}

function DocumentSettings() {
  const [collapsed, setCollapsed] = useState(true);
  const [indexClosed, setIndexClosed] = useState(true);
  return <section aria-label="Document settings" style={{ width: 178, zoom: 2 }}>
    <button type="button" onClick={() => setCollapsed(true)}>Collapse sharing</button>
    <SettingsSectionCard title="Sharing and review preferences" collapsed={collapsed} onToggle={() => setCollapsed(!collapsed)}>
      <Field label="Project reviewer" />
    </SettingsSectionCard>
    <SettingsSectionCard title="文件索引与搜索选项" collapsed={indexClosed} onToggle={() => setIndexClosed(!indexClosed)}>
      <Field label="Index prefix" />
    </SettingsSectionCard>
    <SettingsSectionCard title="Workspace limits" collapsed={false}><p>100 folders</p></SettingsSectionCard>
  </section>;
}

function BlueprintNotifications() {
  const [progress, setProgress] = useState<ProgressToastItem[]>([]);
  const [paper, setPaper] = useState("a4");
  return <section aria-label="Drawing notifications">
    <ChoiceButtons label="Drawing paper size" value={paper} onChange={setPaper}
      options={[{ value: "a4", label: "A4" }, { value: "a3", label: "A3" },
        { value: "poster", label: "Poster", disabled: true }]} />
    <StatusActions variant="message" status={progress.length ? "Drawing export queued" : "Ready to export drawings"}
      leading={<Button onClick={() => setProgress([
      { id: "export", message: "Exporting drawings", progress: .38, status: "running" },
      { id: "publish", message: "Could not publish drawing", progress: 0, status: "error" },
    ])}>Start drawing export</Button>} />
    <ToastStack toasts={progress.length ? [{ id: 1, msg: "Drawing export scheduled" }] : []} />
    <ProgressToastStack toasts={progress} dismissLabel="Dismiss drawing error"
      onDismiss={id => setProgress(items => items.filter(item => item.id !== id))} />
  </section>;
}

function SurveyImage() {
  const [badSource, setBadSource] = useState(false);
  const [zoom, setZoom] = useState<ViewerZoom>(1);
  const [status, setStatus] = useState("");
  const source = badSource ? "data:image/png;base64,broken" :
    "data:image/svg+xml," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="320" height="120"><rect width="320" height="120" fill="navy"/></svg>');
  return <section aria-label="Survey image">
    <div style={{ width: 180, height: 80, display: "flex" }}>
      <ImageViewer src={source} alt="Site survey drawing" zoom={zoom} onZoomChange={setZoom} onReady={setStatus} />
    </div>
    <output aria-label="Drawing load state">{status}</output>
    <Button onClick={() => setBadSource(true)}>Show unavailable image</Button>
  </section>;
}

function SurveyVideo() {
  const [source, setSource] = useState<string>();
  return <section aria-label="Survey camera">
    <VideoPlayer source={source} labels={{
      play: "Play survey video", pause: "Pause survey video", progress: "Position", mute: "Mute",
      unmute: "Unmute", volume: "Volume", loop: "Loop survey video",
    }} onOpen={() => setSource("/survey-camera.webm")} onError={() => setSource(undefined)} />
    <Button onClick={() => setSource(undefined)}>Unload survey video</Button>
  </section>;
}

createRoot(document.getElementById("root")!).render(<OverlayHost><ProjectHeader /><DocumentSearch /><ProjectEditor /><BlueprintViewer /><BlueprintSelection /><BlueprintLibrary /><RevisionDialog /><SavedFilters /><CompatibilityDialogs /><DocumentSettings /><BlueprintNotifications /><SurveyImage /><StrictMode><SurveyVideo /></StrictMode></OverlayHost>);
