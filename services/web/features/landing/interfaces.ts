import type { IconSvgElement } from "@hugeicons/react";
import type { LucideIcon } from "lucide-react";

import type { BillingCycle, LegalBlock } from "./types";

export interface NavItem {
  href: string;
  label: string;
  icon: LucideIcon;
}

export interface Review {
  name: string;
  username: string;
  body: string;
}

export interface PricingPlan {
  id: string;
  name: string;
  description: string;
  price: Record<BillingCycle, string>;
  features: string[];
  featured?: boolean;
  cta: string;
}

export interface FaqItemData {
  question: string;
  answer: string;
}

export interface FooterLink {
  name: string;
  href: string;
}

export interface FooterLinkGroup {
  title: string;
  links: FooterLink[];
}

export interface FooterSocial {
  name: string;
  href: string;
  icon: IconSvgElement;
}

export interface AboutCardData {
  id: string;
  name: string;
  tagline: string;
  description: string;
  icon: LucideIcon;
  iconTone?: "brand" | "purple";
  iconBorder?: boolean;
  featured?: boolean;
  cta?: { label: string; href: string };
}

export interface ContactChannel {
  id: string;
  icon: LucideIcon;
  title: string;
  tagline: string;
  description: string;
  subject?: string;
  cta: string;
}

export interface SupportTopic {
  id: string;
  icon: LucideIcon;
  title: string;
  description: string;
  subject: string;
}

export interface LegalSection {
  id: string;
  title: string;
  blocks: LegalBlock[];
}
