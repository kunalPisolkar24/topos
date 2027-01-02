import type { ReactNode } from "react";

export interface DetailCardProps {
  label: string;
  children: ReactNode;
}

export function DetailCard({ label, children }: DetailCardProps) {
  return (
    <div className="bg-surface-lowest p-4 ring-1 ring-outline-variant/20">
      <p className="font-mono text-[11px] font-medium tracking-widest text-muted-foreground uppercase">{label}</p>
      <div className="mt-1.5 text-sm font-medium break-words">{children}</div>
    </div>
  );
}
