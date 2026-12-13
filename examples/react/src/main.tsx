// SPDX-License-Identifier: GPL-3.0-only
import { useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { Button, Dialog, Field, Menu } from "@deziro/ui-react/controls";
import { Card } from "@deziro/ui-react/patterns";
import { ThemeRoot } from "@deziro/ui-react/theme";
import "@deziro/ui-react/styles/core.css";
import harbor from "./theme.json";
import "./style.css";

function ReadingList() {
  const [mode, setMode] = useState<"light" | "dark">("light");
  const [titles, setTitles] = useState(["A field guide to tides", "Mapping the coast"]);
  const [draft, setDraft] = useState("");
  const [confirm, setConfirm] = useState(false);
  const cancel = useRef<HTMLButtonElement>(null);
  const title = draft.trim();
  const duplicate = titles.includes(title);

  return <ThemeRoot theme={{ ...harbor.modes[mode], mode }}>
    <main className="reading">
      <header>
        <h1>Reading list</h1>
        <Button onClick={() => setMode(mode === "light" ? "dark" : "light")}>
          {mode === "light" ? "Dark mode" : "Light mode"}
        </Button>
      </header>
      <Card>
        <form onSubmit={event => {
          event.preventDefault();
          if (!title || duplicate) return;
          setTitles([...titles, title]);
          setDraft("");
        }}>
          <Field label="Book title" value={draft} onChange={event => setDraft(event.target.value)}
            error={duplicate ? "Already on the list" : undefined} />
          <Button type="submit" tone="primary" disabled={!title || duplicate}>Add book</Button>
        </form>
      </Card>
      <section aria-label="Saved books">
        <header>
          <h2 aria-live="polite">Saved ({titles.length})</h2>
          <Menu label="List actions" options={[
            { id: "reverse", label: "Reverse order", disabled: titles.length < 2 },
            { id: "clear", label: "Clear list", disabled: !titles.length },
          ]} onPick={id => {
            if (id === "reverse") setTitles([...titles].reverse());
            if (id === "clear") setConfirm(true);
          }} />
        </header>
        {titles.length ? <ol>{titles.map(item => <li key={item}>{item}</li>)}</ol> : <p>No books yet</p>}
      </section>
      <Dialog open={confirm} title="Clear reading list?" initialFocus={cancel} onDismiss={() => setConfirm(false)}>
        <p>All saved titles will be removed.</p>
        <div className="actions">
          <Button ref={cancel} onClick={() => setConfirm(false)}>Cancel</Button>
          <Button tone="primary" onClick={() => { setTitles([]); setConfirm(false); }}>Clear books</Button>
        </div>
      </Dialog>
    </main>
  </ThemeRoot>;
}

createRoot(document.getElementById("root")!).render(<ReadingList />);
