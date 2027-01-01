import type { Metadata } from "next";

import { Privacy } from "@/features/landing/components/privacy";

export const metadata: Metadata = {
  title: "Privacy Policy | Topos",
  description:
    "How Topos handles your information — what we collect, what we never keep, and your rights.",
};

export default function PrivacyPage() {
  return <Privacy />;
}
