import type { IconSvgElement } from "@hugeicons/react";
import type { LucideIcon } from "lucide-react";

import type { LegalSection } from "../../interfaces";

export interface LegalSectionProps {
  section: LegalSection;
  index: number;
}

export interface LegalSectionsProps {
  sections: readonly LegalSection[];
}

export interface LegalTocProps {
  sections: readonly LegalSection[];
  title: string;
}

export interface LegalBodyProps {
  updated: string;
  sections: readonly LegalSection[];
  tocTitle: string;
}

export interface LegalContactProps {
  title: string;
  description: string;
  subject: string;
  ctaLabel: string;
}

export interface LegalHeroProps {
  badge: string;
  title: string;
  description: string;
  icon?: LucideIcon;
  hugeIcon?: IconSvgElement;
}
