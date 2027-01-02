import type { LinkedAccount, LinkedAccountResponse } from "../types"
import { toLinkedAccount } from "./to-linked-account"

export function toLinkedAccounts(
  accounts: LinkedAccountResponse[] | null | undefined,
): LinkedAccount[] {
  return (accounts ?? [])
    .map(toLinkedAccount)
    .filter((account): account is LinkedAccount => account !== null)
}
