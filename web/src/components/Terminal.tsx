import type { Copy } from "../i18n";
import { openingTasks, run, suggestions } from "../terminal";
import { TerminalLine } from "./TerminalLine";
import { TrafficLights } from "./TrafficLights";

export function Terminal({ copy }: { copy: Copy }) {
  const { demo } = copy;
  const tasks = openingTasks(demo.focus, demo.backlog);
  return (
    <div className="demo" data-copy={JSON.stringify(demo)}>
      <div className="terminal" role="group" aria-label={demo.label}>
        <div className="t-top" aria-hidden="true">
          <TrafficLights />
        </div>
        <div className="t-screen">
          <div className="t-output" role="log">
            <TerminalLine line={[{ text: "$ ", style: "faint" }, { text: "suru list", style: "plain" }]} />
            {run("suru list", tasks, demo.notHere).lines.map((line, index) => (
              <TerminalLine key={index} line={line} />
            ))}
          </div>
          <form className="t-prompt" hidden>
            <span aria-hidden="true">$</span>
            <input type="text" aria-label={demo.inputLabel} autoComplete="off" autoCapitalize="off" autoCorrect="off" spellCheck={false} enterKeyHint="go" />
          </form>
        </div>
      </div>
      <div className="suggestions" role="group" aria-label={demo.suggestionsLabel} hidden>
        {suggestions(tasks, demo.newTask).map((command) => (
          <button key={command} type="button">
            {command}
          </button>
        ))}
      </div>
    </div>
  );
}
