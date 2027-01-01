import type { LinkedAccount, ListLinkedAccountsResponse } from "../types"
import { toLinkedAccount } from "./to-linked-account"

export function toLinkedAccounts(response: ListLinkedAccountsResponse): LinkedAccount[] {
  return (response.accounts ?? [])
    .map(toLinkedAccount)
    .filter((account): account is LinkedAccount => account !== null)
}
