import type { Metadata } from "next";

import { Terms } from "@/features/landing/components/terms";

export const metadata: Metadata = {
  title: "Terms of Service | Topos",
  description:
    "The ground rules for using Topos — plans and billing, acceptable use, AI-result disclaimers, and liability.",
};

export default function TermsPage() {
  return <Terms />;
}
