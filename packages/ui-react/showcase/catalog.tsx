/// <reference types="vite/client" />
import { useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { ArrowUpRight, BookOpen, ChevronDown, Layers, Moon, Sun } from "lucide-react";
import { Button, ComboBox, Dialog, Field, Select, Tabs } from "../src/controls";
import { Card } from "../src/patterns";
import { ThemeRoot } from "../src/theme";
import retro from "../src/recipes/retro.json";
import flatWhite from "../src/recipes/macos.json";
import liquidGlass from "../src/recipes/liquid-glass.json";
import mica from "../src/recipes/mica.json";
import acrylic from "../src/recipes/acrylic.json";
import scifi from "../src/recipes/scifi.json";
import harbor from "../../../examples/react/src/theme.json";
import reactStarter from "../../../examples/react/README.md?raw";
import nativeStarter from "../../../examples/native/README.md?raw";
import guide from "../../../docs/components.md?raw";
import "../src/styles/core.css";
import "./catalog.css";

const themes = [harbor, flatWhite, liquidGlass, retro, mica, acrylic, scifi];
const themeOptions = themes.map(({ id, name }) => ({ id, label: name }));
const shelves = ["To read", "Reading", "Finished"].map(label => ({ label, value: label }));

function Preview() {
  const [theme, setTheme] = useState(harbor.id);
  const [mode, setMode] = useState<"light" | "dark">("light");
  const [compact, setCompact] = useState(false);
  const [title, setTitle] = useState("A field guide to tides");
  const [shelf, setShelf] = useState("To read");
  const [open, setOpen] = useState(false);
  const [saved, setSaved] = useState("");
  const cancel = useRef<HTMLButtonElement>(null);
  const recipe = themes.find(entry => entry.id === theme)!;
  return <section className="preview" aria-label="Theme preview">
    <div className="preview-settings">
      <Select label="Theme" options={themeOptions} value={theme} onChange={setTheme} />
      <Button aria-pressed={compact} tone={compact ? "primary" : "default"} onClick={() => setCompact(!compact)}>
        Compact
      </Button>
      <Button aria-label={mode === "light" ? "Dark mode" : "Light mode"}
        onClick={() => setMode(mode === "light" ? "dark" : "light")}>
        {mode === "light" ? <Moon size={17} /> : <Sun size={17} />}
      </Button>
    </div>
    <ThemeRoot theme={{ ...recipe.modes[mode], mode }} density={compact ? "compact" : "comfortable"} className="preview-scope">
      <Card className="book-card">
        <h2><BookOpen size={21} aria-hidden /> Reading list</h2>
        <Field label="Book title" value={title} onChange={event => setTitle(event.target.value)} />
        <div className="shelf">
          <label htmlFor="shelf">Shelf</label>
          <ComboBox id="shelf" label="Shelf" width="100%" value={shelf} options={shelves}
            emptyMessage="No matching shelves" onChange={setShelf} />
        </div>
        <Button tone="primary" disabled={!title.trim()} onClick={() => setOpen(true)}>Save book</Button>
      </Card>
      <div role="status">{saved}</div>
      <Dialog open={open} title="Save book?" initialFocus={cancel} onDismiss={() => setOpen(false)}>
        <p className="book-title">{title.trim()} · {shelf}</p>
        <div className="book-actions">
          <Button ref={cancel} onClick={() => setOpen(false)}>Cancel</Button>
          <Button tone="primary" onClick={() => {
            setSaved(`Saved “${title.trim()}” to ${shelf}`);
            setOpen(false);
          }}>Save</Button>
        </div>
      </Dialog>
    </ThemeRoot>
  </section>;
}

// Display the same four-column contract tables that are checked against the public exports.
function contracts(section: string) {
  const body = guide.split("## " + section)[1].split("## ")[0];
  return body.split(/\r?\n/).filter(line => line.startsWith("|")).slice(2).map(line => {
    const [react, native, paint, behavior] = line.slice(1, -1).replaceAll("`", "").split("|").map(cell => cell.trim());
    return { react, native, paint, behavior };
  });
}

const groups = ["Controls", "Patterns"].map(label => ({ label, rows: contracts(label) }));

function Directory() {
  const [group, setGroup] = useState("Controls");
  const [filter, setFilter] = useState("");
  const query = filter.trim().toLowerCase();
  const filtered = groups.map(({ label, rows }) => ({
    label, matches: rows.filter(row => (row.react + " " + row.native).toLowerCase().includes(query)),
  }));
  const active = filtered.find(section => section.label === group && section.matches.length)
    ?? filtered.find(section => section.matches.length);
  return <section className="directory" aria-label="Component directory">
    <Field label="Find a component" type="search" placeholder="React or Go name" value={filter}
      onChange={event => setFilter(event.target.value)} />
    <Tabs label="Component groups" value={active?.label ?? group} onChange={setGroup} activation="automatic" focusPanel={false}
      tabs={filtered.map(({ label, matches }) => {
        return { id: label, disabled: !!active && !matches.length, label: `${label} (${matches.length})`, panel: matches.length ? matches.map(row =>
          <details key={row.react}>
            <summary><span><strong>{row.react}</strong><small>{row.native}</small></span><ChevronDown size={17} /></summary>
            <h3>Theme and states</h3><p>{row.paint}</p>
            <h3>Interaction and ownership</h3><p>{row.behavior}</p>
          </details>) : <p role="status">No matching {label.toLowerCase()}.</p> };
      })} />
  </section>;
}

function Starter({ name, folder, readme }: { name: string; folder: string; readme: string }) {
  const [open, setOpen] = useState(false);
  const [intro, commands] = readme.replaceAll("\r", "").split("```sh\n");
  return <>
    <Button onClick={() => setOpen(true)}>{name} starter</Button>
    <Dialog open={open} onDismiss={() => setOpen(false)} title={name + " starter"}>
      <p>Start in <code>examples/{folder}/</code>.</p>
      <p>{intro.slice(intro.indexOf("\n")).trim().replaceAll("`", "")}</p>
      <pre className="starter-commands">{commands.split("```")[0].trim()}</pre>
      <div className="book-actions"><Button onClick={() => setOpen(false)}>Close</Button></div>
    </Dialog>
  </>;
}

function Catalog() {
  return <ThemeRoot theme={{ ...harbor.modes.light, mode: "light" }} className="catalog">
    <header>
      <strong><Layers size={24} />Deziro UI</strong>
      <nav aria-label="Starters">
        <Starter name="React" folder="react" readme={reactStarter} />
        <Starter name="Native" folder="native" readme={nativeStarter} />
      </nav>
    </header>
    <main>
      <h1>Component library</h1>
      <p>Try a theme and explore the React and MyGo Native APIs.</p>
      <div className="catalog-grid">
        <aside>
          <Preview />
          <a href="?fixture=gallery">Migration gallery <ArrowUpRight /></a>
        </aside>
        <Directory />
      </div>
    </main>
  </ThemeRoot>;
}

createRoot(document.getElementById("root")!).render(<Catalog />);
