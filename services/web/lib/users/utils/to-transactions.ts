import type {
  ListTransactionsResponse,
  PaymentTransaction,
  PaymentTransactionList,
  PaymentTransactionResponse,
} from "../types"
import { toCount } from "./to-count"

function toTransaction(response: PaymentTransactionResponse): PaymentTransaction {
  return {
    id: response.id ?? "",
    status: response.status ?? "",
    subscriptionId: response.subscriptionId ?? "",
    customerId: response.customerId ?? "",
    addressId: response.addressId ?? "",
    origin: response.origin ?? "",
    invoiceNumber: response.invoiceNumber ?? "",
    currencyCode: response.currencyCode ?? "",
    subtotalMinor: toCount(response.subtotalMinor),
    discountMinor: toCount(response.discountMinor),
    taxMinor: toCount(response.taxMinor),
    totalMinor: toCount(response.totalMinor),
    billedAt: response.billedAt ? response.billedAt : null,
    environment: response.environment ?? "",
    invoiceAvailable: response.invoiceAvailable ?? false,
  }
}

export function toTransactions(response: ListTransactionsResponse): PaymentTransactionList {
  return {
    transactions: (response.transactions ?? []).map(toTransaction),
    totalCount: toCount(response.totalCount),
    offset: toCount(response.offset),
    pageSize: toCount(response.pageSize),
  }
}
