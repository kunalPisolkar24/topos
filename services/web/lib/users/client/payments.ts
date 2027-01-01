import { PAYMENT_PROCEDURES } from "../constants"
import type { ListTransactionsInput } from "../interfaces"
import type {
  ListPaymentMethodsResponse,
  ListTransactionsResponse,
  PaymentMethod,
  PaymentTransactionList,
  TransactionInvoiceURLResponse,
} from "../types"
import { toPaymentMethods } from "../utils/to-payment-methods"
import { toTransactions } from "../utils/to-transactions"
import { call } from "./transport"

export async function listPaymentMethods(
  sessionId: string,
  environment?: string,
): Promise<PaymentMethod[]> {
  const response = await call<ListPaymentMethodsResponse>(
    `${PAYMENT_PROCEDURES}/ListPaymentMethods`,
    { environment: environment ?? "" },
    { "X-Session-Id": sessionId },
  )

  return toPaymentMethods(response)
}

export async function getUpdatePaymentMethodTransaction(sessionId: string): Promise<string> {
  const response = await call<{ transactionId?: string }>(
    `${PAYMENT_PROCEDURES}/GetUpdatePaymentMethodTransaction`,
    {},
    { "X-Session-Id": sessionId },
  )

  return response.transactionId ?? ""
}

export async function listTransactions(
  sessionId: string,
  input: ListTransactionsInput,
  environment?: string,
): Promise<PaymentTransactionList> {
  const response = await call<ListTransactionsResponse>(
    `${PAYMENT_PROCEDURES}/ListTransactions`,
    {
      offset: input.offset,
      pageSize: input.pageSize,
      statuses: input.statuses ?? [],
      billedFrom: input.billedFrom ?? undefined,
      billedTo: input.billedTo ?? undefined,
      invoiceContains: input.invoiceContains ?? "",
      environment: environment ?? "",
    },
    { "X-Session-Id": sessionId },
  )

  return toTransactions(response)
}

export async function getTransactionInvoiceURL(
  sessionId: string,
  transactionId: string,
  environment?: string,
): Promise<{ url: string; expiresAt: string | null }> {
  const response = await call<TransactionInvoiceURLResponse>(
    `${PAYMENT_PROCEDURES}/GetTransactionInvoiceURL`,
    { transactionId, environment: environment ?? "" },
    { "X-Session-Id": sessionId },
  )

  return { url: response.url ?? "", expiresAt: response.expiresAt ?? null }
}
