export type BillingCycle = "monthly" | "yearly";

export type LegalBlock =
  | { type: "paragraph"; text: string }
  | { type: "list"; items: string[] };
