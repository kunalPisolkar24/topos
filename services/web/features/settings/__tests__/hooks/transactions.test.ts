import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { DEFAULT_TRANSACTION_PAGE_SIZE, TRANSACTION_STATUSES } from "@/features/settings/components/billing/transactions/constants"
import { useInvoiceDownload } from "@/features/settings/hooks/billing/transactions/use-invoice-download"
import { useTransactionFilterMenu } from "@/features/settings/hooks/billing/transactions/use-transaction-filter-menu"
import { useTransactionFilters } from "@/features/settings/hooks/billing/transactions/use-transaction-filters"
import { useTransactionHistory } from "@/features/settings/hooks/billing/transactions/use-transaction-history"
import { useTransactionPagination } from "@/features/settings/hooks/billing/transactions/use-transaction-pagination"
import { useTransactionSearchFilter } from "@/features/settings/hooks/billing/transactions/use-transaction-search-filter"
import { useTransactions } from "@/features/settings/hooks/billing/transactions/use-transactions"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { PaymentTransaction } from "@/lib/users/types"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({ fetchAuthedJson: vi.fn() }))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
}))

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

function transaction(overrides: Partial<PaymentTransaction> = {}): PaymentTransaction {
  return {
    id: "tx-1",
    status: "paid",
    subscriptionId: "sub-1",
    customerId: "cus-1",
    addressId: "addr-1",
    origin: "paddle",
    invoiceNumber: "INV-100",
    currencyCode: "USD",
    subtotalMinor: 1000,
    discountMinor: 0,
    taxMinor: 0,
    totalMinor: 1000,
    billedAt: "2030-01-01T00:00:00.000Z",
    environment: "production",
    invoiceAvailable: true,
    ...overrides,
  }
}

beforeEach(() => {
  mocks.fetchAuthedJson.mockReset()
})

describe("useTransactionPagination", () => {
  it("defaults to first page and applies each setter (page size resets index)", () => {
    const { result } = renderHook(() => useTransactionPagination())
    expect(result.current.pageIndex).toBe(0)
    expect(result.current.pageSize).toBe(DEFAULT_TRANSACTION_PAGE_SIZE)

    act(() => result.current.onPageIndexChange(3))
    expect(result.current.pageIndex).toBe(3)
    act(() => result.current.resetToFirstPage())
    expect(result.current.pageIndex).toBe(0)

    act(() => result.current.onPageIndexChange(2))
    act(() => result.current.onPageSizeChange(50))
    expect(result.current).toMatchObject({ pageIndex: 0, pageSize: 50 })

    act(() => result.current.onPaginationChange({ pageIndex: 4, pageSize: 20 }))
    expect(result.current).toMatchObject({ pageIndex: 4, pageSize: 20 })
  })
})

describe("useTransactionSearchFilter", () => {
  it("notifies only on actual debounced changes and reset bumps the nonce without notifying", () => {
    const onFiltersChanged = vi.fn()
    const { result } = renderHook(() => useTransactionSearchFilter({ onFiltersChanged }))
    expect(result.current.debouncedSearch).toBe("")
    expect(result.current.resetNonce).toBe(0)

    act(() => result.current.onSearchChange(""))
    expect(onFiltersChanged).not.toHaveBeenCalled()

    act(() => result.current.onSearchChange("inv"))
    expect(result.current.debouncedSearch).toBe("inv")
    expect(onFiltersChanged).toHaveBeenCalledTimes(1)

    act(() => result.current.onSearchChange("inv"))
    expect(onFiltersChanged).toHaveBeenCalledTimes(1)

    act(() => result.current.resetSearch())
    expect(result.current.debouncedSearch).toBe("")
    expect(result.current.resetNonce).toBe(1)
    expect(onFiltersChanged).toHaveBeenCalledTimes(1)
  })
})

describe("useTransactionFilters", () => {
  it("tracks status/date filters, validity, activity, and resets everything", () => {
    const onFiltersChanged = vi.fn()
    const { result } = renderHook(() => useTransactionFilters({ onFiltersChanged }))

    expect(result.current.statuses).toEqual([...TRANSACTION_STATUSES])
    expect(result.current.filters).toEqual({
      invoiceContains: "",
      statuses: [...TRANSACTION_STATUSES],
      billedFrom: "",
      billedTo: "",
    })
    expect(result.current.hasActiveFilters).toBe(false)
    expect(result.current.dateRangeInvalid).toBe(false)

    act(() => result.current.onSearchChange("INV"))
    expect(result.current.hasActiveFilters).toBe(true)
    expect(result.current.filters.invoiceContains).toBe("INV")

    act(() => result.current.onStatusesChange(["paid"]))
    expect(result.current.statuses).toEqual(["paid"])

    act(() => result.current.onBilledFromChange("2030-02-01"))
    act(() => result.current.onBilledToChange("2030-01-01"))
    expect(result.current.dateRangeInvalid).toBe(true)

    act(() => result.current.onBilledToChange("2030-03-01"))
    expect(result.current.dateRangeInvalid).toBe(false)

    act(() => result.current.onBilledFromChange("2030-01-01"))
    act(() => result.current.onBilledToChange("2030-01-01"))
    expect(result.current.dateRangeInvalid).toBe(true)

    const callsBeforeReset = onFiltersChanged.mock.calls.length
    act(() => result.current.onResetFilters())
    expect(result.current.statuses).toEqual([...TRANSACTION_STATUSES])
    expect(result.current.billedFrom).toBe("")
    expect(result.current.billedTo).toBe("")
    expect(result.current.filters.invoiceContains).toBe("")
    expect(result.current.hasActiveFilters).toBe(false)
    expect(result.current.resetNonce).toBe(1)
    expect(onFiltersChanged).toHaveBeenCalledTimes(callsBeforeReset + 1)
  })
})

describe("useTransactions", () => {
  const filters = {
    invoiceContains: " inv ",
    statuses: ["paid", "pending"],
    billedFrom: "2030-01-01",
    billedTo: "2030-01-31",
  }

  it("builds the query string from filters and pagination", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({
      transactions: [transaction()],
      totalCount: 1,
      offset: 20,
      pageSize: 10,
    })
    const { result } = render(() =>
      useTransactions({ filters, pagination: { pageIndex: 2, pageSize: 10 } }),
    )
    await waitFor(() => expect(result.current.transactions).toHaveLength(1))
    expect(result.current.totalCount).toBe(1)

    const url = mocks.fetchAuthedJson.mock.calls[0]?.[0] as string
    const params = new URLSearchParams(url.split("?")[1])
    expect(params.get("offset")).toBe("20")
    expect(params.get("pageSize")).toBe("10")
    expect(params.getAll("statuses")).toEqual(["paid", "pending"])
    expect(params.get("invoiceContains")).toBe("inv")
    expect(params.get("billedFrom")).toBe("2030-01-01T00:00:00.000Z")
    expect(params.get("billedTo")).toBe("2030-02-01T00:00:00.000Z")
  })

  it("omits empty search and date params", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ transactions: [], totalCount: 0, offset: 0, pageSize: 10 })
    render(() =>
      useTransactions({
        filters: { invoiceContains: "   ", statuses: [], billedFrom: "", billedTo: "" },
        pagination: { pageIndex: 0, pageSize: 10 },
      }),
    )
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalled())
    const url = mocks.fetchAuthedJson.mock.calls[0]?.[0] as string
    expect(url).toBe("/api/transactions?offset=0&pageSize=10")
  })

  it("does not fetch when disabled and surfaces errors", async () => {
    const disabled = render(() => useTransactions({ filters, pagination: { pageIndex: 0, pageSize: 10 }, enabled: false }))
    expect(disabled.result.current.isPending).toBe(true)
    expect(mocks.fetchAuthedJson).not.toHaveBeenCalled()

    mocks.fetchAuthedJson.mockRejectedValue(new Error("down"))
    const failing = render(() => useTransactions({ filters, pagination: { pageIndex: 0, pageSize: 10 } }))
    await waitFor(() => expect(failing.result.current.error).not.toBeNull())
    expect(failing.result.current.transactions).toEqual([])
    expect(failing.result.current.totalCount).toBe(0)

    mocks.fetchAuthedJson.mockResolvedValue({ transactions: [], totalCount: 0 })
    act(() => failing.result.current.refetch())
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(2))
  })
})

describe("useTransactionFilterMenu", () => {
  it("lazily loads the profile on first open and derives the min date from createdAt", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({
      user: { id: "u1", createdAt: "2030-01-15T12:00:00.000Z" },
    })
    const { result } = render(() => useTransactionFilterMenu())
    expect(result.current.open).toBe(false)
    expect(result.current.minDate).toBeUndefined()
    expect(mocks.fetchAuthedJson).not.toHaveBeenCalled()

    act(() => result.current.onOpenChange(true))
    await waitFor(() => expect(result.current.minDate).toBeInstanceOf(Date))
    const min = result.current.minDate as Date
    expect(min.getFullYear()).toBe(2030)
    expect(min.getMonth()).toBe(0)
    expect(min.getHours()).toBe(0)

    act(() => result.current.onOpenChange(false))
    expect(result.current.open).toBe(false)
  })

  it("has no min date for missing or invalid createdAt", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ user: { id: "u1" } })
    const missing = render(() => useTransactionFilterMenu())
    act(() => missing.result.current.onOpenChange(true))
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalled())
    expect(missing.result.current.minDate).toBeUndefined()

    mocks.fetchAuthedJson.mockResolvedValue({ user: { id: "u1", createdAt: "junk" } })
    const invalid = render(() => useTransactionFilterMenu())
    act(() => invalid.result.current.onOpenChange(true))
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(2))
    expect(invalid.result.current.minDate).toBeUndefined()
  })
})

describe("useInvoiceDownload", () => {
  it("downloads via a temporary anchor named by invoice number, tracking downloadingId", async () => {
    const gate = deferred<unknown>()
    mocks.fetchAuthedJson.mockReturnValue(gate.promise)
    const clicks: Array<{ href: string; download: string }> = []
    const clickSpy = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(function (this: HTMLAnchorElement) {
        clicks.push({ href: this.href, download: this.download })
      })

    const { result } = render(() => useInvoiceDownload())
    const tx = transaction({ id: "tx/1", invoiceNumber: "INV-100" })
    act(() => result.current.download(tx))
    await waitFor(() => expect(result.current.downloadingId).toBe("tx/1"))
    expect(fetchAuthedJson).toHaveBeenCalledWith("/api/transactions/tx%2F1/invoice", expect.anything())

    await act(async () => gate.resolve({ url: "https://example.com/inv.pdf", expiresAt: null }))
    await waitFor(() => expect(result.current.downloadingId).toBeNull())
    expect(clicks).toEqual([{ href: "https://example.com/inv.pdf", download: "INV-100.pdf" }])
    expect(document.body.querySelector("a")).toBeNull()
    expect(result.current.downloadErrorMessage).toBeNull()
    clickSpy.mockRestore()
  })

  it("falls back to the transaction id for the filename and reports failures", async () => {
    const clicks: string[] = []
    const clickSpy = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(function (this: HTMLAnchorElement) {
        clicks.push(this.download)
      })
    mocks.fetchAuthedJson.mockResolvedValueOnce({ url: "https://x/y.pdf", expiresAt: null })
    const { result } = render(() => useInvoiceDownload())
    act(() => result.current.download(transaction({ id: "tx-9", invoiceNumber: "" })))
    await waitFor(() => expect(clicks).toEqual(["tx-9.pdf"]))

    mocks.fetchAuthedJson.mockRejectedValueOnce(new Error("boom"))
    act(() => result.current.download(transaction()))
    await waitFor(() =>
      expect(result.current.downloadErrorMessage).toBe("Unable to download that invoice. Please try again."),
    )
    expect(result.current.downloadingId).toBeNull()
    clickSpy.mockRestore()
  })
})

describe("useTransactionHistory", () => {
  it("composes filters+pagination, deriving counts/ranges and disabling queries when invalid", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({
      transactions: [transaction()],
      totalCount: 25,
      offset: 0,
      pageSize: 10,
    })
    const { result } = render(() => useTransactionHistory())

    await waitFor(() => expect(result.current.transactions).toHaveLength(1))
    expect(result.current).toMatchObject({ totalCount: 25, pageCount: 3, rangeStart: 1, rangeEnd: 10 })
    expect(result.current.columns.length).toBeGreaterThan(0)

    act(() => result.current.onPageIndexChange(2))
    expect(result.current).toMatchObject({ pageIndex: 2, rangeStart: 21, rangeEnd: 25 })

    act(() => result.current.onPageSizeChange(50))
    expect(result.current).toMatchObject({ pageIndex: 0, pageSize: 50, pageCount: 1, rangeEnd: 25 })

    act(() => result.current.onBilledFromChange("2030-03-01"))
    act(() => result.current.onBilledToChange("2030-01-01"))
    expect(result.current.dateRangeInvalid).toBe(true)
    const callsWhileInvalid = mocks.fetchAuthedJson.mock.calls.length
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 30))
    })
    expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(callsWhileInvalid)

    act(() => result.current.onResetFilters())
    expect(result.current.dateRangeInvalid).toBe(false)
    expect(result.current.statuses).toEqual([...TRANSACTION_STATUSES])
    expect(result.current.resetNonce).toBe(1)
  })

  it("disables the query with no statuses selected and ranges empty totals to zero", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ transactions: [], totalCount: 0, offset: 0, pageSize: 10 })
    const { result } = render(() => useTransactionHistory())
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalled())
    expect(result.current).toMatchObject({ pageCount: 1, rangeStart: 0, rangeEnd: 0 })

    const calls = mocks.fetchAuthedJson.mock.calls.length
    act(() => result.current.onStatusesChange([]))
    expect(result.current.statuses).toEqual([])
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(calls))
  })
})
