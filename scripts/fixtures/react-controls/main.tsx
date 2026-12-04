import { useState } from "react";
import { createRoot } from "react-dom/client";
import { Button, Field } from "@deziro/ui-react/controls";
import { FieldGroup } from "@deziro/ui-react/patterns";
import { TextField } from "@deziro/ui-react/components/TextField";
import "@deziro/ui-react/styles/core.css";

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

createRoot(document.getElementById("root")!).render(<ProjectEditor />);
