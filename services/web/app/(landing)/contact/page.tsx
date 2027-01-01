import type { Metadata } from "next";

import { Contact } from "@/features/landing/components/contact";

export const metadata: Metadata = {
  title: "Contact | Topos",
  description:
    "Get in touch with the Topos team — general questions, feedback, partnerships, and support.",
};

export default function ContactPage() {
  return <Contact />;
}
