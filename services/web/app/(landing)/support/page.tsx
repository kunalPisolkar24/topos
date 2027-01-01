import type { Metadata } from "next";

import { Support } from "@/features/landing/components/support";

export const metadata: Metadata = {
  title: "Support | Topos",
  description:
    "Get help with Topos — getting started, billing and Premium, and questions about detection results.",
};

export default function SupportPage() {
  return <Support />;
}
