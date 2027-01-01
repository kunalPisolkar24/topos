import type { ReactNode } from "react";

export interface DetailCardProps {
  label: string;
  children: ReactNode;
}

export function DetailCard({ label, children }: DetailCardProps) {
  return (
    <div className="rounded-xl border bg-card p-4">
      <p className="text-[11px] font-bold tracking-widest text-muted-foreground uppercase">{label}</p>
      <div className="mt-1.5 text-sm font-medium break-words">{children}</div>
    </div>
  );
}
