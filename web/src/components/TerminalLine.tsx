import { classOf, type Line, sparkColors, type Span } from "../terminal";

function Letters({ text }: { text: string }) {
  return [...text].map((letter, index) => (
    <span key={index} className={`t-spark${Math.floor((index * sparkColors) / text.length)}`}>
      {letter}
    </span>
  ));
}

function Part({ part }: { part: Span }) {
  return <span className={classOf(part)}>{part.style === "rainbow" ? <Letters text={part.text} /> : part.text}</span>;
}

export function TerminalLine({ line }: { line: Line }) {
  return (
    <div className="t-line">
      {line.map((part, index) => (
        <Part key={index} part={part} />
      ))}
    </div>
  );
}
