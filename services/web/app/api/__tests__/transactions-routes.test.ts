// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { GET as invoiceGet } from "@/app/api/transactions/[transactionId]/invoice/route"
import { GET as transactionsGet } from "@/app/api/transactions/route"
import { getTransactionInvoiceURL, listTransactions } from "@/lib/users/client"
import { UsersServiceError } from "@/lib/users/errors"
import { makeRequest } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(async () => ({ sessionId: "sess-1" })),
  logWarn: vi.fn(),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/users/client", () => ({
  listTransactions: vi.fn(),
  getTransactionInvoiceURL: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: mocks.logWarn, debug: vi.fn(), info: vi.fn() }),
}))

vi.mock("@/lib/config/public-env", () => ({
  publicEnv: { paddle: { environment: "sandbox" } },
}))

beforeEach(() => {
  vi.mocked(listTransactions).mockReset()
  vi.mocked(getTransactionInvoiceURL).mockReset()
  mocks.logWarn.mockClear()
  mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
})

describe("GET /api/transactions", () => {
  it("parses defaults", async () => {
    vi.mocked(listTransactions).mockResolvedValue({ transactions: [], totalCount: 0, offset: 0, pageSize: 10 } as never)
    const res = await transactionsGet(makeRequest("http://localhost/api/transactions"))
    expect(res.status).toBe(200)
    expect(listTransactions).toHaveBeenCalledWith(
      "sess-1",
      { offset: 0, pageSize: 1, statuses: [], billedFrom: null, billedTo: null, invoiceContains: "" },
      "sandbox",
    )
  })

  it("parses paging, statuses, dates and search; clamps page size", async () => {
    vi.mocked(listTransactions).mockResolvedValue({ transactions: [] } as never)
    await transactionsGet(
      makeRequest(
        "http://localhost/api/transactions?offset=20&pageSize=500&statuses=paid,pending&statuses= billed &billedFrom=2030-01-01&billedTo=2030-02-01&invoiceContains=INV-1",
      ),
    )
    expect(listTransactions).toHaveBeenCalledWith(
      "sess-1",
      {
        offset: 20,
        pageSize: 100,
        statuses: ["paid", "pending", "billed"],
        billedFrom: "2030-01-01",
        billedTo: "2030-02-01",
        invoiceContains: "INV-1",
      },
      "sandbox",
    )
  })

  it.each([
    ["offset=-1&pageSize=0", 0, 1],
    ["offset=abc&pageSize=xyz", 0, 10],
    ["offset=1.5&pageSize=2.5", 0, 10],
    ["pageSize=3", 0, 3],
  ])("sanitizes paging %s", async (query, offset, pageSize) => {
    vi.mocked(listTransactions).mockResolvedValue({ transactions: [] } as never)
    await transactionsGet(makeRequest(`http://localhost/api/transactions?${query}`))
    expect(listTransactions).toHaveBeenCalledWith(
      "sess-1",
      expect.objectContaining({ offset, pageSize }),
      "sandbox",
    )
  })

  it.each(["billedFrom=junk", "billedTo=junk", "billedFrom=2030-01-01&billedTo=junk"])(
    "rejects invalid dates (%s) with 400",
    async (query) => {
      const res = await transactionsGet(makeRequest(`http://localhost/api/transactions?${query}`))
      expect(res.status).toBe(400)
      await expect(res.json()).resolves.toEqual({ error: "Bad Request" })
      expect(listTransactions).not.toHaveBeenCalled()
    },
  )
})

describe("GET /api/transactions/[transactionId]/invoice", () => {
  const params = { params: Promise.resolve({ transactionId: "tx-1" }) }

  it("returns the invoice for the paddle environment", async () => {
    vi.mocked(getTransactionInvoiceURL).mockResolvedValue({ url: "https://x/inv.pdf", expiresAt: "2030-01-01" })
    const res = await invoiceGet(makeRequest("http://localhost/api/transactions/tx-1/invoice"), params)
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ url: "https://x/inv.pdf", expiresAt: "2030-01-01" })
    expect(getTransactionInvoiceURL).toHaveBeenCalledWith("sess-1", "tx-1", "sandbox")
  })

  it("returns 502 when the downstream url is empty", async () => {
    vi.mocked(getTransactionInvoiceURL).mockResolvedValue({ url: "", expiresAt: null })
    const res = await invoiceGet(makeRequest("http://localhost/api/transactions/tx-1/invoice"), params)
    expect(res.status).toBe(502)
    expect(mocks.logWarn).toHaveBeenCalled()
  })

  it.each([
    ["failed_precondition", 409, "Invoice unavailable"],
    ["not_found", 404, "Transaction not found"],
  ] as const)("maps %s", async (code, status, error) => {
    vi.mocked(getTransactionInvoiceURL).mockRejectedValue(new UsersServiceError(code, "x"))
    const res = await invoiceGet(makeRequest("http://localhost/api/transactions/tx-1/invoice"), params)
    expect(res.status).toBe(status)
    await expect(res.json()).resolves.toEqual({ error })
  })

  it("falls through to 502 for other users errors", async () => {
    vi.mocked(getTransactionInvoiceURL).mockRejectedValue(new UsersServiceError("internal", "boom"))
    const res = await invoiceGet(makeRequest("http://localhost/api/transactions/tx-1/invoice"), params)
    expect(res.status).toBe(502)
  })
})
