import type { ReactNode } from "react";

export function Grid({ type: Tag = "div", children }: { type?: "div" | "ul"; children: ReactNode }) {
  return <Tag className="grid">{children}</Tag>;
}

export type ColumnSize = "full" | "xl" | "md";

export function Column({ type: Tag = "div", size, children }: { type?: "div" | "li"; size: ColumnSize; children: ReactNode }) {
  return <Tag className={`column column-${size}`}>{children}</Tag>;
}
