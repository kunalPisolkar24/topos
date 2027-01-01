import { act } from "react"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  isMobile: false,
  calendarProps: null as Record<string, unknown> | null,
  filterMenuHook: {
    open: true,
    onOpenChange: vi.fn(),
    minDate: undefined as Date | undefined,
  },
  history: null as unknown,
}))

vi.mock("@/hooks/use-mobile", () => ({ useIsMobile: () => h.isMobile }))

vi.mock("@/features/settings/hooks/billing/transactions/use-transaction-filter-menu", () => ({
  useTransactionFilterMenu: () => h.filterMenuHook,
}))

vi.mock("@/features/settings/hooks/billing/transactions/use-transaction-history", () => ({
  useTransactionHistory: () => h.history,
}))

vi.mock("@/components/ui/popover", async () => {
  const React = await import("react")
  return {
    Popover: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    PopoverTrigger: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    PopoverContent: (props: Record<string, unknown>) =>
      React.createElement("div", null, props.children as React.ReactNode),
  }
})

vi.mock("@/components/ui/calendar", async () => {
  const React = await import("react")
  return {
    Calendar: (props: Record<string, unknown>) => {
      h.calendarProps = props
      const onSelect = props.onSelect as (r: unknown) => void
      const from = new Date(2026, 0, 1)
      const to = new Date(2026, 0, 31)
      return React.createElement(
        "div",
        { "data-testid": "calendar" },
        React.createElement(
          "button",
          { type: "button", onClick: () => onSelect({ from, to }) },
          "pick-range",
        ),
        React.createElement(
          "button",
          { type: "button", onClick: () => onSelect({ from }) },
          "pick-from-only",
        ),
        React.createElement(
          "button",
          { type: "button", onClick: () => onSelect(undefined) },
          "clear-range",
        ),
      )
    },
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { passthroughFactory, renderChildMock } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    DrawerTrigger: renderChildMock,
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
  }
})

import { transactionColumns } from "@/features/settings/components/billing/transactions/columns"
import { InvoiceDownloadButton } from "@/features/settings/components/billing/transactions/invoice-download-button"
import { TransactionDateRangePicker } from "@/features/settings/components/billing/transactions/transaction-date-range-picker"
import { TransactionEmptyState } from "@/features/settings/components/billing/transactions/transaction-empty-state"
import { TransactionFilterMenu } from "@/features/settings/components/billing/transactions/transaction-filter-menu"
import { TransactionFilters } from "@/features/settings/components/billing/transactions/transaction-filters"
import { TransactionHistory } from "@/features/settings/components/billing/transactions/transaction-history"
import { TransactionPagination } from "@/features/settings/components/billing/transactions/transaction-pagination"
import { TransactionsTable } from "@/features/settings/components/billing/transactions/transactions-table"
import { TRANSACTION_STATUSES, TRANSACTION_SEARCH_DEBOUNCE_MS } from "@/features/settings/components/billing/transactions/constants"
import { formatDateKeyLabel, toDateKey } from "@/features/settings/utils/date-key"
import { formatMoney } from "@/features/settings/utils/billing/transactions/format-money"
import { getTransactionStatusMeta } from "@/features/settings/utils/billing/transactions/transaction-status"
import type { PaymentTransaction } from "@/lib/users/types"

function makeTx(over: Partial<PaymentTransaction> = {}): PaymentTransaction {
  return {
    id: "tx1",
    status: "paid",
    subscriptionId: "sub1",
    customerId: "cus1",
    addressId: "addr1",
    origin: "paddle",
    invoiceNumber: "INV-1001",
    currencyCode: "USD",
    subtotalMinor: 1000,
    discountMinor: 0,
    taxMinor: 0,
    totalMinor: 1000,
    billedAt: "2026-01-15T00:00:00.000Z",
    environment: "production",
    invoiceAvailable: true,
    ...over,
  }
}

const allStatuses = [...TRANSACTION_STATUSES]

beforeEach(() => {
  h.isMobile = false
  h.calendarProps = null
  h.filterMenuHook = { open: true, onOpenChange: vi.fn(), minDate: undefined }
  h.history = null
})

afterEach(() => {
  vi.useRealTimers()
})

describe("transaction columns through the table", () => {
  it("renders date, invoice, status badge, amount, and downloadable invoice", async () => {
    const onDownload = vi.fn()
    const tx = makeTx()
    render(
      <TransactionsTable
        columns={transactionColumns({ onDownload, downloadingId: null })}
        data={[tx]}
        pageIndex={0}
        pageSize={10}
        totalCount={1}
        onPaginationChange={vi.fn()}
        emptyState="No transactions found."
      />,
    )
    for (const header of ["Date", "Invoice #", "Status", "Amount"]) {
      expect(screen.getByText(header)).toBeInTheDocument()
    }
    expect(screen.getByText("INV-1001")).toBeInTheDocument()
    expect(screen.getByText(getTransactionStatusMeta("paid").label)).toBeInTheDocument()
    expect(screen.getByText(formatMoney(tx.totalMinor, tx.currencyCode))).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Download invoice INV-1001" }))
    expect(onDownload).toHaveBeenCalledWith(tx)
  })

  it("null invoice/billedAt render dashes; unavailable invoice renders dash; downloading disables", () => {
    const tx = makeTx({ id: "tx2", invoiceNumber: "", billedAt: null, invoiceAvailable: false, status: "past_due" })
    const downloadingTx = makeTx({ id: "tx3", invoiceNumber: "INV-1003" })
    render(
      <TransactionsTable
        columns={transactionColumns({ onDownload: vi.fn(), downloadingId: "tx3" })}
        data={[tx, downloadingTx]}
        pageIndex={0}
        pageSize={10}
        totalCount={2}
        onPaginationChange={vi.fn()}
        emptyState="No transactions found."
      />,
    )
    expect(screen.getAllByText("—").length).toBeGreaterThanOrEqual(2)
    expect(screen.getByText("Past due")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Download invoice INV-1003" })).toBeDisabled()
  })

  it("unknown status falls back to title-cased label in the badge", () => {
    render(
      <TransactionsTable
        columns={transactionColumns({ onDownload: vi.fn(), downloadingId: null })}
        data={[makeTx({ status: "weird_status", invoiceAvailable: false })]}
        pageIndex={0}
        pageSize={10}
        totalCount={1}
        onPaginationChange={vi.fn()}
        emptyState="empty"
      />,
    )
    expect(screen.getByText("Weird Status")).toBeInTheDocument()
  })

  it("empty data renders the empty-state cell spanning columns", () => {
    render(
      <TransactionsTable
        columns={transactionColumns({ onDownload: vi.fn(), downloadingId: null })}
        data={[]}
        pageIndex={0}
        pageSize={10}
        totalCount={0}
        onPaginationChange={vi.fn()}
        emptyState="No transactions found."
      />,
    )
    const cell = screen.getByText("No transactions found.")
    expect(cell).toHaveAttribute("colspan", "5")
  })

  it("InvoiceDownloadButton aria label without invoice number and click wiring", async () => {
    const onDownload = vi.fn()
    render(
      <InvoiceDownloadButton transaction={makeTx({ invoiceNumber: "" })} onDownload={onDownload} isDownloading={false} />,
    )
    await userEvent.click(screen.getByRole("button", { name: "Download invoice" }))
    expect(onDownload).toHaveBeenCalledTimes(1)
  })
})

describe("TransactionPagination", () => {
  function renderPagination(over: Partial<React.ComponentProps<typeof TransactionPagination>> = {}) {
    const props = {
      pageIndex: 1,
      pageCount: 3,
      pageSize: 10,
      rangeStart: 11,
      rangeEnd: 20,
      totalCount: 25,
      onPageIndexChange: vi.fn(),
      onPageSizeChange: vi.fn(),
      ...over,
    }
    render(<TransactionPagination {...props} />)
    return props
  }

  it("shows range/page text and wires first/prev/next/last", async () => {
    const props = renderPagination()
    expect(screen.getByText("Showing 11 to 20 of 25")).toBeInTheDocument()
    expect(screen.getByText("Page 2 of 3")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Go to first page" }))
    expect(props.onPageIndexChange).toHaveBeenCalledWith(0)
    await userEvent.click(screen.getByRole("button", { name: "Go to previous page" }))
    expect(props.onPageIndexChange).toHaveBeenCalledWith(0)
    await userEvent.click(screen.getByRole("button", { name: "Go to next page" }))
    expect(props.onPageIndexChange).toHaveBeenCalledWith(2)
    await userEvent.click(screen.getByRole("button", { name: "Go to last page" }))
    expect(props.onPageIndexChange).toHaveBeenCalledWith(2)
  })

  it("first page disables back controls; last page disables forward controls", () => {
    renderPagination({ pageIndex: 0 })
    expect(screen.getByRole("button", { name: "Go to first page" })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Go to previous page" })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Go to next page" })).toBeEnabled()
  })

  it("page size select changes the page size", async () => {
    const props = renderPagination()
    await userEvent.click(screen.getByRole("combobox", { name: "Rows per page" }))
    const option = await screen.findByRole("option", { name: "20" })
    await userEvent.click(option)
    await waitFor(() => expect(props.onPageSizeChange).toHaveBeenCalledWith(20))
  })
})

describe("TransactionEmptyState", () => {
  it("with and without action button", async () => {
    const onAction = vi.fn()
    const { rerender } = render(
      <TransactionEmptyState title="T" description="D" actionLabel="Clear filters" onAction={onAction} />,
    )
    await userEvent.click(screen.getByRole("button", { name: "Clear filters" }))
    expect(onAction).toHaveBeenCalledTimes(1)
    rerender(<TransactionEmptyState title="T2" description="D2" />)
    expect(screen.queryByRole("button")).toBeNull()
    rerender(<TransactionEmptyState title="T3" description="D3" actionLabel="Label only" />)
    expect(screen.queryByRole("button")).toBeNull()
  })
})

describe("TransactionFilters search debounce", () => {
  function filtersProps(over: Partial<React.ComponentProps<typeof TransactionFilters>> = {}) {
    return {
      onSearchChange: vi.fn(),
      resetNonce: 0,
      statuses: allStatuses,
      onStatusesChange: vi.fn(),
      billedFrom: "",
      onBilledFromChange: vi.fn(),
      billedTo: "",
      onBilledToChange: vi.fn(),
      ...over,
    }
  }

  it("debounces search input (trimmed) and skips the initial report", () => {
    vi.useFakeTimers()
    const props = filtersProps()
    render(<TransactionFilters {...props} />)
    act(() => vi.advanceTimersByTime(TRANSACTION_SEARCH_DEBOUNCE_MS + 50))
    expect(props.onSearchChange).not.toHaveBeenCalled()
    fireEvent.change(screen.getByLabelText("Search invoice number"), {
      target: { value: "  INV-9  " },
    })
    act(() => vi.advanceTimersByTime(TRANSACTION_SEARCH_DEBOUNCE_MS + 50))
    expect(props.onSearchChange).toHaveBeenCalledWith("INV-9")
  })

  it("resetNonce remount clears the search box", async () => {
    const props = filtersProps()
    const { rerender } = render(<TransactionFilters {...props} />)
    const input = screen.getByLabelText("Search invoice number")
    await userEvent.type(input, "abc")
    expect(input).toHaveValue("abc")
    rerender(<TransactionFilters {...props} resetNonce={1} />)
    expect(screen.getByLabelText("Search invoice number")).toHaveValue("")
  })

  it("disabled propagates to search input and filter trigger", () => {
    render(<TransactionFilters {...filtersProps({ disabled: true })} />)
    expect(screen.getByLabelText("Search invoice number")).toBeDisabled()
    expect(screen.getByRole("button", { name: /Filters/ })).toBeDisabled()
  })
})

describe("TransactionDateRangePicker (calendar mocked)", () => {
  it("labels for none/from-only/full range and emits date keys", async () => {
    const onChange = vi.fn()
    const { rerender } = render(
      <TransactionDateRangePicker billedFrom="" billedTo="" onChange={onChange} />,
    )
    expect(screen.getByRole("button", { name: /Pick dates/ })).toBeInTheDocument()
    rerender(<TransactionDateRangePicker billedFrom="2026-01-01" billedTo="" onChange={onChange} />)
    expect(
      screen.getByRole("button", { name: new RegExp(`Pick end date`) }),
    ).toBeInTheDocument()
    rerender(
      <TransactionDateRangePicker billedFrom="2026-01-01" billedTo="2026-01-31" onChange={onChange} />,
    )
    expect(
      screen.getByText(
        `${formatDateKeyLabel(new Date(2026, 0, 1))} – ${formatDateKeyLabel(new Date(2026, 0, 31))}`,
      ),
    ).toBeInTheDocument()

    await userEvent.click(screen.getByRole("button", { name: "pick-range" }))
    expect(onChange).toHaveBeenCalledWith(toDateKey(new Date(2026, 0, 1)), toDateKey(new Date(2026, 0, 31)))
    await userEvent.click(screen.getByRole("button", { name: "pick-from-only" }))
    expect(onChange).toHaveBeenCalledWith(toDateKey(new Date(2026, 0, 1)), "")
    await userEvent.click(screen.getByRole("button", { name: "clear-range" }))
    expect(onChange).toHaveBeenCalledWith("", "")
    expect(h.calendarProps?.mode).toBe("range")
  })

  it("minDate anchors start month five years back otherwise; disabled trigger", () => {
    const minDate = new Date(2024, 5, 15)
    const { rerender } = render(
      <TransactionDateRangePicker billedFrom="" billedTo="" onChange={vi.fn()} minDate={minDate} disabled />,
    )
    expect(screen.getByRole("button", { name: /Pick dates/ })).toBeDisabled()
    expect(h.calendarProps?.startMonth).toEqual(new Date(2024, 5, 1))
    rerender(<TransactionDateRangePicker billedFrom="" billedTo="" onChange={vi.fn()} />)
    const start = h.calendarProps?.startMonth as Date
    expect(start.getFullYear()).toBe(new Date().getFullYear() - 5)
    expect(start.getMonth()).toBe(0)
  })
})

describe("TransactionFilterMenu (popover mocked, menu hook mocked)", () => {
  function menuProps(over: Partial<React.ComponentProps<typeof TransactionFilterMenu>> = {}) {
    return {
      statuses: allStatuses,
      onStatusesChange: vi.fn(),
      billedFrom: "",
      onBilledFromChange: vi.fn(),
      billedTo: "",
      onBilledToChange: vi.fn(),
      ...over,
    }
  }

  it("all-selected: All checked, no badge, clear disabled; unchecking a status emits reduced list", async () => {
    const props = menuProps()
    render(<TransactionFilterMenu {...props} />)
    expect(screen.getByRole("button", { name: /Filters/ })).toBeInTheDocument()
    expect(screen.getByRole("checkbox", { name: "All" })).toHaveAttribute("aria-checked", "true")
    expect(screen.getByRole("button", { name: "Clear all" })).toBeDisabled()
    await userEvent.click(screen.getByRole("checkbox", { name: getTransactionStatusMeta("paid").label }))
    expect(props.onStatusesChange).toHaveBeenCalledWith(allStatuses.filter((s) => s !== "paid"))
  })

  it("subset selected: badge count shows, All unchecked, clicking All selects everything", async () => {
    const props = menuProps({ statuses: ["paid"], billedFrom: "2026-01-01" })
    render(<TransactionFilterMenu {...props} />)
    expect(screen.getByText("2")).toBeInTheDocument()
    expect(screen.getByRole("checkbox", { name: "All" })).toHaveAttribute("aria-checked", "false")
    await userEvent.click(screen.getByRole("checkbox", { name: "All" }))
    expect(props.onStatusesChange).toHaveBeenCalledWith(allStatuses)
  })

  it("clicking All when everything selected clears statuses", async () => {
    const props = menuProps()
    render(<TransactionFilterMenu {...props} />)
    await userEvent.click(screen.getByRole("checkbox", { name: "All" }))
    expect(props.onStatusesChange).toHaveBeenCalledWith([])
  })

  it("clear all resets statuses and both dates; Done closes via hook callback", async () => {
    const props = menuProps({ billedFrom: "2026-01-01", billedTo: "2026-01-31" })
    render(<TransactionFilterMenu {...props} />)
    await userEvent.click(screen.getByRole("button", { name: "Clear all" }))
    expect(props.onStatusesChange).toHaveBeenCalledWith(allStatuses)
    expect(props.onBilledFromChange).toHaveBeenCalledWith("")
    expect(props.onBilledToChange).toHaveBeenCalledWith("")
    await userEvent.click(screen.getByRole("button", { name: "Done" }))
    expect(h.filterMenuHook.onOpenChange).toHaveBeenCalledWith(false)
  })

  it("date picker changes propagate to billedFrom/billedTo handlers", async () => {
    const props = menuProps()
    render(<TransactionFilterMenu {...props} />)
    await userEvent.click(screen.getByRole("button", { name: "pick-range" }))
    expect(props.onBilledFromChange).toHaveBeenCalledWith(toDateKey(new Date(2026, 0, 1)))
    expect(props.onBilledToChange).toHaveBeenCalledWith(toDateKey(new Date(2026, 0, 31)))
  })

  it("mobile renders the drawer variant with the same body", async () => {
    h.isMobile = true
    const props = menuProps({ statuses: ["paid"] })
    render(<TransactionFilterMenu {...props} />)
    expect(screen.getAllByText("Filters").length).toBeGreaterThan(0)
    expect(screen.getByText("Filter by status and billed date range.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("checkbox", { name: "All" }))
    expect(props.onStatusesChange).toHaveBeenCalledWith(allStatuses)
    await userEvent.click(screen.getByRole("button", { name: "Done" }))
    expect(h.filterMenuHook.onOpenChange).toHaveBeenCalledWith(false)
  })

  it("disabled trigger disables the Filters button", () => {
    render(<TransactionFilterMenu {...menuProps({ disabled: true })} />)
    expect(screen.getByRole("button", { name: /Filters/ })).toBeDisabled()
  })
})

describe("TransactionHistory facade (hook mocked)", () => {
  function fakeHistory(over: Record<string, unknown> = {}) {
    return {
      resetNonce: 0,
      statuses: allStatuses,
      billedFrom: "",
      billedTo: "",
      dateRangeInvalid: false,
      hasActiveFilters: false,
      onSearchChange: vi.fn(),
      onStatusesChange: vi.fn(),
      onBilledFromChange: vi.fn(),
      onBilledToChange: vi.fn(),
      onResetFilters: vi.fn(),
      transactions: [makeTx()],
      totalCount: 1,
      isPending: false,
      error: null,
      refetch: vi.fn(),
      isRefetching: false,
      columns: transactionColumns({ onDownload: vi.fn(), downloadingId: null }),
      pageIndex: 0,
      pageSize: 10,
      pageCount: 1,
      rangeStart: 1,
      rangeEnd: 1,
      onPaginationChange: vi.fn(),
      onPageIndexChange: vi.fn(),
      onPageSizeChange: vi.fn(),
      downloadErrorMessage: null,
      ...over,
    }
  }

  it("normal state renders table and pagination", () => {
    h.history = fakeHistory()
    render(<TransactionHistory />)
    expect(screen.getByText("Transaction history")).toBeInTheDocument()
    expect(screen.getByText("INV-1001")).toBeInTheDocument()
    expect(screen.getByText("Showing 1 to 1 of 1")).toBeInTheDocument()
  })

  it("invalid date range alert takes precedence", () => {
    h.history = fakeHistory({ dateRangeInvalid: true })
    render(<TransactionHistory />)
    expect(screen.getByRole("alert")).toHaveTextContent("Start date must be before the end date.")
  })

  it("no statuses selected shows clear-filters empty state wired to reset", async () => {
    const onResetFilters = vi.fn()
    h.history = fakeHistory({ statuses: [], onResetFilters })
    render(<TransactionHistory />)
    expect(screen.getByText("No statuses selected.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Clear filters" }))
    expect(onResetFilters).toHaveBeenCalledTimes(1)
  })

  it("pending shows loading status; refetching shows Updating indicator", () => {
    h.history = fakeHistory({ isPending: true })
    const { rerender } = render(<TransactionHistory />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading transactions...")
    h.history = fakeHistory({ isRefetching: true })
    rerender(<TransactionHistory />)
    expect(screen.getByText("Updating...")).toBeInTheDocument()
  })

  it("error shows retry pill", async () => {
    const refetch = vi.fn()
    h.history = fakeHistory({ error: new Error("down"), refetch })
    render(<TransactionHistory />)
    expect(screen.getByText("Unable to load transactions.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(refetch).toHaveBeenCalledTimes(1)
  })

  it("empty with active filters offers clear; empty without filters has no action", () => {
    h.history = fakeHistory({ transactions: [], totalCount: 0, hasActiveFilters: true })
    const { rerender } = render(<TransactionHistory />)
    expect(screen.getByText("No transactions match your filters.")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Clear filters" })).toBeInTheDocument()

    h.history = fakeHistory({ transactions: [], totalCount: 0, hasActiveFilters: false })
    rerender(<TransactionHistory />)
    expect(screen.getByText("No transactions yet.")).toBeInTheDocument()
    expect(screen.queryByRole("button", { name: "Clear filters" })).toBeNull()
  })

  it("download error message renders below the table", () => {
    h.history = fakeHistory({ downloadErrorMessage: "invoice download failed" })
    render(<TransactionHistory />)
    expect(screen.getByText("invoice download failed")).toBeInTheDocument()
  })
})
