import type { LucideIcon } from "lucide-react";

export interface NavActionsProps {
  showTheme?: boolean;
  className?: string;
  loginClassName?: string;
}

export interface MobileNavLinkProps {
  href: string;
  label: string;
  icon: LucideIcon;
  onNavigate?: () => void;
}
