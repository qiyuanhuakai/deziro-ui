import { useMemo, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { Button, ComboBox, ContextMenu, Dialog, Disclosure, DisclosureView, Field, Menu, Select, Slider, Tabs, type ContextMenuProps } from "@deziro/ui-react/controls";
import { Card, ItemCard, ItemCardAction, ItemCardBadge, ItemCardBadges, ItemCardContent, ItemCardMeta, RadialMenu, SearchablePicker, SearchField, ShortcutKeys, ShortcutRemove, StatusActions, VirtualList, type RadialDock, type VirtualListHandle, type VirtualListPage } from "@deziro/ui-react/patterns";
import { ThemeRoot, WindowSurface, useThemePart, type ResolvedTheme } from "@deziro/ui-react/theme";
import { BUILTIN_THEMES, isBuiltinTheme } from "@deziro/ui-react/theme-ids";
import * as metadata from "@deziro/ui-react/themes";
import switchyard from "./switchyard.json";
import station from "./station.json";
import "@deziro/ui-react/styles/preset-select.css";
import plain from "./plain.json";
import migrated from "./legacy-rail-sample.json";
import flatWhite from "@deziro/ui-react/recipes/macos.json";
import liquidGlass from "@deziro/ui-react/recipes/liquid-glass.json";
import scifi from "@deziro/ui-react/recipes/scifi.json";
import retro from "@deziro/ui-react/recipes/retro.json";
import mica from "@deziro/ui-react/recipes/mica.json";
import acrylic from "@deziro/ui-react/recipes/acrylic.json";
import "@deziro/ui-react/styles/reset.css";
import "@deziro/ui-react/styles/core.css";
import "@deziro/ui-react/styles/desktop-shell.css";
import "@deziro/ui-react/styles/components/shortcut-keys.css";

function PartProbe({ id }: { id: string }) {
  const part = useThemePart("community.audio.knob", { size: 44, radius: 0, fill: "", text: "", border: "" },
    { hovered: true, focused: true, disabled: id === "disabled" });
  return <span hidden data-part={id} data-value={JSON.stringify(part)} />;
}

const paper: ResolvedTheme = { recipes: {
  "community.audio.knob": { default: { size: 56, fill: "surface" }, hover: { fill: "accent" },
    focus: { border: "focus" }, disabled: { text: "muted" } },
}, id: "paper", mode: "light", tokens: {
  background: "#f2f0e9", surface: "#fffdf8", popup: "#fffdf8", text: "#242422",
  muted: "#55544f", accent: "#1757c2", onAccent: "#ffffff", border: "#73706a",
  focus: "#1757c2", selected: "#dce8fb", radius: 6, blur: 0,
} };
const dusk: ResolvedTheme = { id: "dusk", mode: "dark", tokens: {
  background: "#141c2a", surface: "#24334c", popup: "rgba(25, 37, 57, 0.94)", text: "#eef3ff",
  muted: "#b5c5df", accent: "#adcbff", onAccent: "#18233a", border: "#a4b7d6",
  focus: "#adcbff", selected: "#344e73", radius: 12, blur: 12,
} };
const states = [{ id: "todo", label: "To do" }, { id: "blocked", label: "Blocked", disabled: true },
  { id: "doing", label: "In progress" }, { id: "done", label: "Done" }];
const queueOptions = states.map(({ id, ...state }) => ({ value: id, ...state }));
const projectActions = [
  { id: "copy", label: "Copy project" },
  { id: "locked", label: "Publish locked project", disabled: true },
  { id: "organize", label: "Organize project", children: [
    { id: "blocked-archive", label: "Archive as admin", disabled: true },
    { id: "archive", label: "Archive project" },
    { id: "destination", label: "Move to folder", children: [
      { id: "design", label: "Design folder" },
      { id: "research", label: "Research folder" },
    ] },
  ] },
  { id: "rename", label: "Rename project" },
];

function Editor() {
  const [open, setOpen] = useState(false);
  const [accent, setAccent] = useState("#ac2142");
  const [state, setState] = useState("todo");
  const [queue, setQueue] = useState("todo");
  const [queueBusy, setQueueBusy] = useState(false);
  const [note, setNote] = useState("Draft title");
  const [picked, setPicked] = useState("");
  const [context, setContext] = useState<Pick<ContextMenuProps, "anchor" | "point"> | null>(null);
  const [fileAction, setFileAction] = useState("");
  const [signal, setSignal] = useState(25);
  const [gain, setGain] = useState(0);

  return <div onKeyDown={event => {
    if (event.key === "F3") {
      event.preventDefault();
      setQueueBusy(value => !value);
      return;
    }
    if (event.key !== "F2") return;
    event.preventDefault();
    setAccent(value => value === "#ac2142" ? "#077448" : "#ac2142");
  }}>
    <ThemeRoot theme={paper} overrides={{ accent }} motion="reduce" dir="rtl">
      <PartProbe id="active" /><PartProbe id="disabled" />
      <section aria-label="Paper workspace" className="deziro-desktop-shell">
        <Button tone="primary">Paper action</Button>
        <p id="project-guideline">Notes are internal.</p>
        <Field id="project-notes" label="Workspace notes" value={note} aria-describedby="project-guideline"
          description="Shown in the workspace." error={note.length < 4 ? "Use at least four characters." : undefined}
          onChange={event => setNote(event.currentTarget.value)} />
        <Field label="Project location" defaultValue={"folder/".repeat(70)} readOnly />
        <Field label="Archived project name" defaultValue="Original" disabled />
        <Slider min={0} max={100} step={5} aria-label="Signal level" aria-valuetext={`${signal}%`}
          value={signal} onChange={event => {
            const input = event.currentTarget;
            input.dataset.reactChanges = String(Number(input.dataset.reactChanges ?? 0) + 1);
            setSignal(input.valueAsNumber);
          }} />
        <Slider min={0} max={100} step={5} aria-label="Locked level" value={40} disabled />
        <Slider min={-10} max={10} step="any" aria-label="Continuous gain" value={gain}
          onChange={event => setGain(event.currentTarget.valueAsNumber)}
          onKeyDown={event => { if (event.key === "ArrowRight") event.preventDefault(); }} />
        <ThemeRoot theme={dusk} density="compact">
          <PartProbe id="inner" />
          <section aria-label="Nested inspector">
            <Button tone="primary">Inspector action</Button>
            <Button onClick={() => setOpen(true)}>Edit project</Button>
            <Dialog open={open} title="Edit project status" onDismiss={() => setOpen(false)}>
              <Select label="Status" options={states} value={state} onChange={setState} />
              <ComboBox label="Project queue" emptyMessage="No matching stages" options={queueOptions}
                value={queue} onChange={setQueue} busy={queueBusy} keepFocusOnSelect />
              <output aria-label="Selected queue">{queue}</output>
              <Menu label="Project actions" options={projectActions} onPick={setPicked} />
              <output aria-label="Chosen action">{picked}</output>
              <Button onClick={() => setOpen(false)}>Close editor</Button>
            </Dialog>
          </section>
        </ThemeRoot>
      </section>
    </ThemeRoot>
    <ThemeRoot theme={paper} overrides={{ accent: "#422075" }}>
      <section aria-label="Sibling workspace">
        <Button tone="primary">Sibling action</Button>
        <Button onContextMenu={event => {
          event.preventDefault();
          setContext({ anchor: event.currentTarget, point: { x: event.clientX, y: event.clientY } });
        }} onKeyDown={event => {
          if (event.key !== "F10" || !event.shiftKey) return;
          event.preventDefault();
          setContext({ anchor: event.currentTarget });
        }}>Project file</Button>
        <output aria-label="File action">{fileAction}</output>
        {context && <ContextMenu {...context} label="File actions" options={projectActions}
          onDismiss={() => setContext(null)} onPick={setFileAction} />}
      </section>
    </ThemeRoot>
  </div>;
}

function EdgeTools() {
  const [state, setState] = useState("todo");
  const [queue, setQueue] = useState("todo");
  return <ThemeRoot theme={dusk} dir="rtl">
    <Select label="Edge status" options={states} value={state} onChange={setState} />
    <ComboBox label="Edge queue" emptyMessage="No matching stages" options={queueOptions} value={queue} onChange={setQueue} />
    <output aria-label="Selected edge queue">{queue}</output>
  </ThemeRoot>;
}

function ScrollTools() {
  const [mounted, setMounted] = useState(true);
  const [state, setState] = useState("todo");
  return <>
    <button onClick={() => setMounted(false)}>Remove scrolling tools</button>
    {mounted && <ThemeRoot theme={paper}>
      <div aria-label="Scrolling tools" style={{ height: 144, overflow: "auto", transform: "translateX(0)" }}>
        <div style={{ height: 72 }} />
        <Select label="Scrolling status" options={states} value={state} onChange={setState} />
        <div style={{ height: 300 }} />
      </div>
    </ThemeRoot>}
  </>;
}

const builtinRecipes = [
  ["FlatWhite", flatWhite], ["Liquid Glass", liquidGlass], ["Sci-Fi", scifi],
  ["Retro", retro], ["Mica", mica], ["Acrylic", acrylic],
] as const;
if ("loadBuiltinTheme" in metadata || metadata.BUILTIN_THEMES !== BUILTIN_THEMES) throw new Error("Expected metadata-only theme exports");
if (builtinRecipes.length !== BUILTIN_THEMES.length ||
    !builtinRecipes.every(([, recipe]) => isBuiltinTheme(recipe.id)) || isBuiltinTheme("fixture-only")) {
  throw new Error("Built-in recipe exports disagree with the packaged theme IDs");
}

function RecipeTools() {
  const [mode, setMode] = useState<"light" | "dark">("light");
  const [material, setMaterial] = useState<"auto" | "opaque">("auto");
  const [open, setOpen] = useState(false);
  const [track, setTrack] = useState("north");
  const [tab, setTab] = useState<"overview" | "details" | "offline">("overview");
  const [surfaceOpacity, setSurfaceOpacity] = useState<number | undefined>();
  const [authorTheme, setAuthorTheme] = useState<
    typeof switchyard | typeof plain | typeof migrated | typeof builtinRecipes[number][1]
  >(switchyard);
  const [compact, setCompact] = useState(false);
  const [query, setQuery] = useState("");
  const theme = { ...authorTheme.modes[mode], mode };
  return <ThemeRoot theme={theme} motion="reduce" material={material} surfaceOpacity={surfaceOpacity}
    density={compact ? "compact" : "comfortable"}>
    <WindowSurface className="recipe-window-sample">Window material sample</WindowSurface>
    <section aria-label="Switchyard project form">
      <StatusActions status="Healthy" positive />
      <StatusActions status="Waiting" />
      <Card aria-label="Signal card">
        <Button tone="primary">Apply signal</Button>
        <Button tone="primary" disabled>Signal offline</Button>
        <Field label="Track number" aria-invalid="true" />
        <Field label="Signal code" monospace defaultValue="SW-12" />
        <SearchField label="Find a signal" query={query} onQueryChange={setQuery} />
      </Card>
      <Tabs label="Signal views" value={tab} onChange={setTab} tabs={[
        { id: "overview", label: "Overview", panel: <>Signal overview</> },
        { id: "details", label: "Details", panel: <>Signal details</> },
        { id: "offline", label: "Offline", panel: null, disabled: true },
      ]} />
      <Button onClick={() => setSurfaceOpacity(value => value === 0 ? undefined : 0)}>Toggle tab surface opacity</Button>
      <Button onClick={() => setMode(current => current === "light" ? "dark" : "light")}>Switch mode</Button>
      <Button onClick={() => { setAuthorTheme(plain); setMaterial("auto"); }}>Use plain theme</Button>
      <Button onClick={() => setCompact(true)}>Use compact controls</Button>
      <Button onClick={() => {
        setAuthorTheme(migrated);
        setMaterial("auto");
        setCompact(false);
      }}>Use migrated palette</Button>
      {builtinRecipes.map(([name, descriptor]) => (
        <Button key={name} onClick={() => { setAuthorTheme(descriptor); setMaterial("auto"); setCompact(false); }}>
          Use {name}
        </Button>
      ))}
      <Button onClick={() => setOpen(true)}>Open signal editor</Button>
      <Dialog open={open} title="Signal editor" onDismiss={() => setOpen(false)}>
        <Select label="Track direction" options={[{ id: "north", label: "North" }, { id: "west", label: "West" }]}
          value={track} onChange={setTrack} />
        <Button onClick={() => setMaterial(current => current === "auto" ? "opaque" : "auto")}>Switch popup material</Button>
      </Dialog>
    </section>
  </ThemeRoot>;
}

createRoot(document.getElementById("scope-root")!).render(<Editor />);
createRoot(document.getElementById("edge-root")!).render(<EdgeTools />);
createRoot(document.getElementById("scroll-root")!).render(<ScrollTools />);
createRoot(document.getElementById("recipe-root")!).render(<RecipeTools />);

function SectionTools() {
  const [view, setView] = useState<"outline" | "archive" | "notes">("outline");
  const [open, setOpen] = useState(false);
  const [metadataOpen, setMetadataOpen] = useState(false);
  return <ThemeRoot theme={dusk} dir="rtl">
    <Button>Before sections</Button>
    <Tabs label="Project views" value={view} onChange={setView} tabs={[
      { id: "outline", label: "Outline", panel: <Button>Outline action</Button> },
      { id: "archive", label: "Archive", disabled: true, panel: <Button>Archive action</Button> },
      { id: "notes", label: "记录项目当前状态和下一步", panel: <Field label="Project memo" defaultValue="Draft" /> },
    ]} />
    <Disclosure label="Project details" open={open} onOpenChange={setOpen}>
      <Field label="Detail value" />
    </Disclosure>
    <Button onClick={() => setOpen(false)}>Collapse details externally</Button>
    <Button onClick={() => setView("outline")}>Select outline externally</Button>
    <ThemeRoot theme={paper} dir="ltr">
      <DisclosureView label="File metadata" open={metadataOpen} onOpenChange={setMetadataOpen}
        data-testid="file-metadata" renderTrigger={button => <Button {...button} tone="primary" />}>
        {metadataOpen && <Field label="File owner" />}
      </DisclosureView>
      <Tabs label="Issue views" value="open" onChange={() => {}} orientation="vertical" tabs={[
        { id: "open", label: "Open issues", panel: <>No open issues</> },
        { id: "closed", label: "Closed issues", panel: <>No closed issues</> },
      ]} />
    </ThemeRoot>
  </ThemeRoot>;
}

createRoot(document.getElementById("sections-root")!).render(<SectionTools />);

function FileShelf() {
  const [total, setTotal] = useState(2_000);
  const [selected, select] = useState(-1);
  const [compact, setCompact] = useState(false);
  const [alternateColor, setAlternateColor] = useState(false);
  const [mixedHeights, setMixedHeights] = useState(false);
  const [shelfVisible, setShelfVisible] = useState(true);
  const [inserted, setInserted] = useState(false);
  const [removed, setRemoved] = useState(() => new Set<number>());
  const viewport = useRef<VirtualListHandle>(null);
  const calls = useRef<number>(0);
  const source = useMemo(() => {
    const start = performance.now();
    const rows = Array.from({ length: total }, (_, index) => ({ id: index, name: `File ${index}` }));
    return { rows, indexMs: performance.now() - start };
  }, [total]);
  const rows = useMemo(() => {
    const remaining = removed.size === 0 ? source.rows : source.rows.filter(row => !removed.has(row.id));
    return inserted ? [{ id: -1, name: "Newly arrived file" }, ...remaining] : remaining;
  }, [source.rows, removed, inserted]);
  return <section aria-label="File shelf example" data-index-ms={source.indexMs}>
    <Button onClick={() => { setTotal(100_000); calls.current = 0; }}>Use large shelf</Button>
    <Button onClick={() => viewport.current?.scrollToIndex({ index: Math.floor(total / 2), align: "start" })}>Read middle files</Button>
    <Button onClick={() => viewport.current?.scrollToIndex({ index: 10, align: "start" })}>Read early files</Button>
    <Button onClick={() => select(total - 1)}>Select last file without scrolling</Button>
    <Button onClick={() => { calls.current = 0; }}>Reset row counter</Button>
    <Button onClick={event => { event.currentTarget.dataset.rowCalls = String(calls.current); }}>Read row counter</Button>
    <Button onClick={() => setCompact(value => !value)}>Change shelf density</Button>
    <Button onClick={() => setAlternateColor(value => !value)}>Change shelf color</Button>
    <Button onClick={() => setMixedHeights(value => !value)}>Change shelf row heights</Button>
    <Button onClick={() => setShelfVisible(value => !value)}>{shelfVisible ? "Hide shelf" : "Show shelf"}</Button>
    <Button onClick={() => setInserted(true)}>Receive new file</Button>
    <output aria-label="Selected file">{selected}</output>
    <ThemeRoot theme={paper} density={compact ? "compact" : "comfortable"}
      overrides={{ controlHeight: 28, accent: alternateColor ? "#006050" : paper.tokens.accent }}>
      <div style={{ height: 240 }} hidden={!shelfVisible}>
        <VirtualList ref={viewport} label="Files" items={rows} itemKey={row => row.id} overscan={120}
          layoutKey={mixedHeights ? "mixed" : "uniform"} visible={shelfVisible}
          renderItem={row => {
            calls.current++;
            const rowHeight = mixedHeights ? `calc(var(--deziro-control-height) + ${row.id % 3 * 18}px)`
              : "var(--deziro-control-height)";
            return <div data-file={row.id} style={{ height: rowHeight }}>
              <span>{row.name}</span> <button type="button" onClick={() => setRemoved(ids => new Set(ids).add(row.id))}>
                Remove {row.name}
              </button>
            </div>;
          }} />
      </div>
    </ThemeRoot>
  </section>;
}

const pageRows = Array.from({ length: 20 }, (_, index) => ({ id: index, name: `Result ${index}` }));
function FilePages() {
  const [cursor, setCursor] = useState(0);
  const [phase, setPhase] = useState<VirtualListPage["phase"]>("ready");
  const [requests, setRequests] = useState(0);
  return <section aria-label="Paged file search">
    <Button onClick={() => setPhase("failed")}>Reject page</Button>
    <Button onClick={() => { setCursor(value => value + 1); setPhase("ready"); }}>Advance file cursor</Button>
    <output aria-label="Page requests">{requests}</output>
    <div style={{ height: 190 }}>
      <VirtualList label="File search results" items={pageRows} itemKey={row => row.id}
        renderItem={row => <div style={{ height: 30 }}>{row.name}</div>}
        page={{ key: cursor, phase, onRequest: () => { setRequests(current => current + 1); setPhase("loading"); } }} />
    </div>
  </section>;
}

function FileActions() {
  const [dock, setDock] = useState<RadialDock>("");
  const [active, setActive] = useState("inspect");
  const [result, setResult] = useState(0);
  const edges = [["", "Full circle"], ["left", "Left edge"], ["right", "Right edge"], ["top", "Top edge"]] as const;
  return <section aria-label="File actions">
    {edges.map(([edge, label]) => <Button key={label} onClick={() => setDock(edge)}>{label}</Button>)}
    <output aria-label="File marked">{result}</output>
    <div style={{ display: "flex", width: 320, height: 320 }}>
      <RadialMenu dock={dock}
        inner={{ label: "File tools", slots: 4, items: [
          { id: "inspect", label: "Inspect file", active: active === "inspect", onSelect: () => setActive("inspect") },
          { id: "organize", label: "Organize file", active: active === "organize",
            onSelect: () => setActive("organize"), onPointerMove: () => setActive("organize") },
        ] }}
        outer={{ label: "File operations", slots: 4, items: [
          { id: "mark", label: "Mark file", detail: "Orchard map", onSelect: () => setResult(current => current + 1) },
        ] }} />
    </div>
  </section>;
}

const documents = Array.from({ length: 18 }, (_, id) => ({
  id, label: "File " + String(id).padStart(2, "0"), detail: "Project documents",
}));

function FilePicker() {
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const [opened, setOpened] = useState<string[]>([]);
  const items = documents.filter(item => item.label.toLowerCase().includes(query.toLowerCase()));

  return <section aria-label="Open a file">
    <div style={{ display: "flex", height: 170 }}>
      <SearchablePicker label="Filter files" query={query} items={items} activeIndex={active}
        empty="No matching files" onQueryChange={next => { setQuery(next); setActive(0); }}
        onMove={delta => setActive(index => Math.max(0, Math.min(index + delta, items.length - 1)))}
        onHighlight={item => setActive(items.indexOf(item))}
        onActivate={item => setOpened(files => [...files, item.label])} />
    </div>
    <output aria-label="Opened files">{opened.join(", ")}</output>
  </section>;
}

function ProjectExport() {
  const [open, setOpen] = useState(false);
  const [format, setFormat] = useState("project");
  const [saved, setSaved] = useState("");
  return <ThemeRoot theme={paper} dir="rtl">
    <section aria-label="Project export example" style={{ width: "min(100%, 20rem)" }}>
      <Button onClick={() => setOpen(true)}>Export project archive</Button>
      <Dialog open={open} title="导出项目归档并保留原始资料和说明" onDismiss={() => setOpen(false)}>
        <Field label="ProjectStorageLocationForArchivalDocumentsAndValidationReports"
          description="此位置用于存放归档文件、校验清单及后续恢复所需的资料。"
          defaultValue="Orchard/archive" />
        <Select label="Archive format" appearance="desktop" value={format} onChange={setFormat} options={[
          { id: "project", label: "完整项目归档和全部校验清单" },
          { id: "unavailable", label: "Unavailable format", disabled: true },
          { id: "report", label: "VerificationReportsForTheSelectedProjectAndArchive" },
        ]} />
        <Button onClick={() => { setSaved(format); setOpen(false); }}>ExportAllSelectedProjectVerifications</Button>
      </Dialog>
      <output aria-label="Exported format">{saved}</output>
    </section>
  </ThemeRoot>;
}

// Poison the surrounding select variables with an opt-in desktop preset.
// A local default ComboBox must track Field, including in its portal.
function ScopedQueues() {
  const [value, setValue] = useState("todo");
  const [compact, setCompact] = useState(false);
  const [dark, setDark] = useState(false);
  const mode = dark ? "dark" : "light";
  const common = { emptyMessage: "No stages", options: queueOptions, value, onChange: setValue };
  return <section aria-label="Nested queues" data-deziro-preset-select="retro" onKeyDown={event => {
    if (event.key === "F4") {
      event.preventDefault();
      setDark(value => !value);
    }
  }}>
    <ThemeRoot theme={{ ...station.modes[mode], mode }} material={dark ? "opaque" : "auto"}
      overrides={{ controlHeight: 48, controlPadding: 18, fontSize: 18, letterSpacing: 1 }}
      density={compact ? "compact" : "comfortable"}>
      <Button onClick={() => setCompact(value => !value)}>Change queue density</Button>
      <Field label="Stage name" defaultValue="Active" />
      <ComboBox {...common} label="Scoped queue" />
      <ComboBox {...common} label="Invalid queue" invalid aria-errormessage="queue-error" />
      <p id="queue-error">This stage is already closed</p>
      <ComboBox {...common} label="Disabled queue" disabled />
      <ComboBox {...common} label="Preset queue" appearance="desktop" />
    </ThemeRoot>
  </section>;
}

function ProjectFileCard() {
  const [saved, setSaved] = useState(false);
  return <ItemCard role="article" aria-label="Budget file" selected={saved} compact>
    <ItemCardMeta heading="Budget.xlsx" detail="31 KB" actions={
      <ItemCardAction active={saved} onClick={() => setSaved(current => !current)}>Favorite file</ItemCardAction>
    } />
    <ItemCardContent>Fiscal year estimates</ItemCardContent>
    <ItemCardBadges><ItemCardBadge>Finance</ItemCardBadge></ItemCardBadges>
  </ItemCard>;
}

createRoot(document.getElementById("list-root")!).render(
  <ThemeRoot theme={paper}><FileShelf /><FilePages /><FileActions /><FilePicker /><FileIndexStatus /><ProjectExport /><ProjectFileCard /><FileShortcut /><ScopedQueues /></ThemeRoot>,
);

function FileShortcut() {
  const [removed, setRemoved] = useState(false);
  return <section aria-label="Project shortcut">
    <ShortcutKeys keys={removed ? [] : ["Ctrl", "F"]} placeholder="Unassigned" unset={removed} />
    <ShortcutRemove label="Remove folder shortcut" disabled={removed} onClick={() => setRemoved(true)} />
    <ThemeRoot theme={dusk}>
      <ShortcutKeys keys={["Alt", "F"]} />
    </ThemeRoot>
  </section>;
}

function FileIndexStatus() {
  const [ready, setReady] = useState(false);
  return <section aria-label="File index" style={{ maxWidth: 240 }}>
    <StatusActions status={ready ? "Index is ready" : "The file index is out of date"} positive={ready}>
      <Button disabled={ready} onClick={() => setReady(true)}>Refresh index</Button>
    </StatusActions>
  </section>;
}
