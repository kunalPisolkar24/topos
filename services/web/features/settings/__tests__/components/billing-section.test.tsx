import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  paddleConfigured: true,
  billing: {
    usage: null as unknown,
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isRefetching: false,
    onUpgrade: vi.fn(),
    planCard: null as unknown,
    transactionsRef: { current: null },
    hasSeenTransactions: false,
  },
  methodCard: {
    details: null as { title: string; subtitle?: string } | null,
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isRefetching: false,
    canUpdate: false,
    status: "idle" as string,
    openUpdate: vi.fn(async () => undefined),
  },
  addressCard: {
    lines: [] as string[],
    address: null as Record<string, string> | null,
    canUpdate: false,
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isRefetching: false,
    isUpdateOpen: false,
    setIsUpdateOpen: vi.fn(),
    openUpdate: vi.fn(),
    handleSubmit: vi.fn(),
    isUpdating: false,
    errorMessage: null as string | null,
  },
  addressDialogProps: null as Record<string, unknown> | null,
}))

vi.mock("@/lib/config/public-env", () => ({
  publicEnv: {
    paddle: {
      get isConfigured() {
        return h.paddleConfigured
      },
    },
    turnstile: { isConfigured: true },
  },
}))

vi.mock("@/features/settings/hooks/billing/use-billing-section", () => ({
  useBillingSection: () => h.billing,
}))
vi.mock("@/features/settings/hooks/billing/payment-method/use-payment-method-card", () => ({
  usePaymentMethodCard: () => h.methodCard,
}))
vi.mock("@/features/settings/hooks/billing/payment-address/use-payment-address-card", () => ({
  usePaymentAddressCard: () => h.addressCard,
}))

vi.mock("@/features/settings/components/billing/payment-address/payment-address-dialog", async () => {
  const React = await import("react")
  return {
    PaymentAddressDialog: (props: Record<string, unknown>) => {
      h.addressDialogProps = props
      return React.createElement("div", { "data-testid": "address-dialog" }, "address-dialog")
    },
  }
})

vi.mock("@/features/settings/components/billing/transactions/transaction-history", async () => {
  const React = await import("react")
  return {
    TransactionHistory: () =>
      React.createElement("div", { "data-testid": "transaction-history" }, "history"),
  }
})

import { BillingSection } from "@/features/settings/components/billing/billing-section"
import { PaymentAddressCard, PaymentAddressCardSkeleton } from "@/features/settings/components/billing/payment-address/payment-address-card"
import { PaymentMethodCard, PaymentMethodCardSkeleton } from "@/features/settings/components/billing/payment-method/payment-method-card"
import type { Usage } from "@/lib/users/types"

const usage: Usage = { dailyCount: 2, totalCount: 9, remaining: 8, dailyLimit: 10, premium: false }

function fakePlanCard() {
  return {
    subscription: null,
    display: {
      kind: "free",
      heading: "Spark plan",
      badgeLabel: "Free",
      badgeVariant: "outline",
      detail: null,
      isPremium: false,
      canManage: false,
      showUpgrade: true,
    },
    onManageSubscription: vi.fn(),
    manageDialog: { open: false },
  }
}

beforeEach(() => {
  h.paddleConfigured = true
  h.billing = {
    usage: null,
    isPending: false,
    error: null,
    refetch: vi.fn(),
    isRefetching: false,
    onUpgrade: vi.fn(),
    planCard: fakePlanCard(),
    transactionsRef: { current: null },
    hasSeenTransactions: false,
  }
  h.methodCard = {
    details: null,
    isPending: false,
    error: null,
    refetch: vi.fn(),
    isRefetching: false,
    canUpdate: false,
    status: "idle",
    openUpdate: vi.fn(async () => undefined),
  }
  h.addressCard = {
    lines: [],
    address: null,
    canUpdate: false,
    isPending: false,
    error: null,
    refetch: vi.fn(),
    isRefetching: false,
    isUpdateOpen: false,
    setIsUpdateOpen: vi.fn(),
    openUpdate: vi.fn(),
    handleSubmit: vi.fn(),
    isUpdating: false,
    errorMessage: null,
  }
  h.addressDialogProps = null
})

describe("PaymentMethodCard (hook mocked)", () => {
  it("pending shows loading status and skeleton", () => {
    h.methodCard.isPending = true
    render(<PaymentMethodCard />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading payment method...")
  })

  it("error shows retry pill wired to refetch", async () => {
    h.methodCard.error = new Error("down")
    render(<PaymentMethodCard />)
    expect(screen.getByText("Unable to load payment method.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.methodCard.refetch).toHaveBeenCalledTimes(1)
  })

  it("details with subtitle, update enabled when idle and paddle configured, click opens update", async () => {
    h.methodCard.details = { title: "Visa •• 4242", subtitle: "Expires 12/2028" }
    h.methodCard.canUpdate = true
    render(<PaymentMethodCard />)
    expect(screen.getByText("Visa •• 4242")).toBeInTheDocument()
    expect(screen.getByText("Expires 12/2028")).toBeInTheDocument()
    const update = screen.getByRole("button", { name: "Update" })
    expect(update).toBeEnabled()
    await userEvent.click(update)
    expect(h.methodCard.openUpdate).toHaveBeenCalledTimes(1)
  })

  it("details without subtitle omit the subtitle line; skeleton component renders", () => {
    h.methodCard.details = { title: "PayPal ada@example.com" }
    const { rerender } = render(<PaymentMethodCard />)
    expect(screen.getByText("PayPal ada@example.com")).toBeInTheDocument()
    rerender(<PaymentMethodCardSkeleton />)
    expect(screen.queryByText("Payment method")).toBeNull()
    expect(document.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(2)
  })

  it("no details shows empty copy; canUpdate false hides button; non-idle status labels Updating and disables", () => {
    const { rerender } = render(<PaymentMethodCard />)
    expect(screen.getByText("No payment method on file.")).toBeInTheDocument()
    expect(screen.queryByRole("button", { name: /Update/ })).toBeNull()

    h.methodCard.canUpdate = true
    h.methodCard.status = "updating"
    h.methodCard.details = { title: "Visa •• 4242" }
    rerender(<PaymentMethodCard />)
    expect(screen.getByRole("button", { name: /Updating/ })).toBeDisabled()
  })

  it("update disabled when paddle not configured even if idle and canUpdate", () => {
    h.paddleConfigured = false
    h.methodCard.canUpdate = true
    h.methodCard.details = { title: "Visa •• 4242" }
    render(<PaymentMethodCard />)
    expect(screen.getByRole("button", { name: "Update" })).toBeDisabled()
  })
})

describe("PaymentAddressCard (hook mocked)", () => {
  it("pending shows loading status; skeleton component renders", () => {
    h.addressCard.isPending = true
    const { rerender } = render(<PaymentAddressCard />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading payment address...")
    rerender(<PaymentAddressCardSkeleton />)
    expect(document.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(2)
  })

  it("error shows retry pill", async () => {
    h.addressCard.error = new Error("down")
    render(<PaymentAddressCard />)
    expect(screen.getByText("Unable to load payment address.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.addressCard.refetch).toHaveBeenCalledTimes(1)
  })

  it("no lines shows empty copy even when canUpdate", () => {
    h.addressCard.canUpdate = true
    render(<PaymentAddressCard />)
    expect(screen.getByText("No payment address on file.")).toBeInTheDocument()
    expect(screen.queryByRole("button", { name: "Update" })).toBeNull()
  })

  it("lines render details; update button gated by canUpdate and calls openUpdate", async () => {
    h.addressCard.lines = ["12 Analytical Way", "San Francisco, CA 94105"]
    const { rerender } = render(<PaymentAddressCard />)
    expect(screen.getByText("12 Analytical Way")).toBeInTheDocument()
    expect(screen.queryByRole("button", { name: "Update" })).toBeNull()

    h.addressCard.canUpdate = true
    rerender(<PaymentAddressCard />)
    await userEvent.click(screen.getByRole("button", { name: "Update" }))
    expect(h.addressCard.openUpdate).toHaveBeenCalledTimes(1)
  })

  it("updating state disables the update button with Updating label", () => {
    h.addressCard.lines = ["12 Analytical Way"]
    h.addressCard.canUpdate = true
    h.addressCard.isUpdating = true
    render(<PaymentAddressCard />)
    expect(screen.getByRole("button", { name: /Updating/ })).toBeDisabled()
  })

  it("open update dialog mounts with mapped initial values", async () => {
    h.addressCard.lines = ["12 Analytical Way"]
    h.addressCard.canUpdate = true
    h.addressCard.address = {
      firstLine: "12 Analytical Way",
      secondLine: "Suite 3",
      region: "CA",
      city: "San Francisco",
      postalCode: "94105",
      countryCode: "US",
    }
    h.addressCard.isUpdateOpen = true
    h.addressCard.errorMessage = "save broke"
    render(<PaymentAddressCard />)
    expect(await screen.findByTestId("address-dialog")).toBeInTheDocument()
    expect(h.addressDialogProps).toMatchObject({
      open: true,
      initialValues: {
        firstLine: "12 Analytical Way",
        secondLine: "Suite 3",
        region: "CA",
        city: "San Francisco",
        postalCode: "94105",
        countryCode: "US",
      },
      isPending: false,
      errorMessage: "save broke",
    })
    expect(h.addressDialogProps?.onOpenChange).toBe(h.addressCard.setIsUpdateOpen)
    expect(h.addressDialogProps?.onSubmit).toBe(h.addressCard.handleSubmit)
  })

  it("open flag without address does not mount the dialog", () => {
    h.addressCard.lines = ["12 Analytical Way"]
    h.addressCard.isUpdateOpen = true
    h.addressCard.address = null
    render(<PaymentAddressCard />)
    expect(screen.queryByTestId("address-dialog")).toBeNull()
  })
})

describe("BillingSection composition (hooks mocked)", () => {
  it("pending shows billing loading status with skeletons and transactions placeholder", () => {
    h.billing.isPending = true
    render(<BillingSection />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading billing...")
    expect(screen.queryByTestId("transaction-history")).toBeNull()
  })

  it("error shows retry pill wired to refetch", async () => {
    h.billing.error = new Error("down")
    h.billing.usage = usage
    render(<BillingSection />)
    expect(screen.getByText("Unable to load billing details.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.billing.refetch).toHaveBeenCalledTimes(1)
  })

  it("missing usage also shows error pill", () => {
    h.billing.usage = null
    render(<BillingSection />)
    expect(screen.getByText("Unable to load billing details.")).toBeInTheDocument()
  })

  it("normal renders plan card, payment method, address; unseen transactions stay placeholder", async () => {
    h.billing.usage = usage
    h.methodCard.details = { title: "Visa •• 4242" }
    h.addressCard.lines = ["12 Analytical Way"]
    render(<BillingSection />)
    expect(screen.getByText("Spark plan")).toBeInTheDocument()
    expect(screen.getByText("Visa •• 4242")).toBeInTheDocument()
    expect(screen.getByText("12 Analytical Way")).toBeInTheDocument()
    expect(screen.queryByTestId("transaction-history")).toBeNull()
    await userEvent.click(screen.getByRole("button", { name: "Upgrade now" }))
    expect(h.billing.onUpgrade).toHaveBeenCalledTimes(1)
  })

  it("seen transactions loads the real history section (mocked module)", async () => {
    h.billing.usage = usage
    h.billing.hasSeenTransactions = true
    render(<BillingSection />)
    await waitFor(() => expect(screen.getByTestId("transaction-history")).toBeInTheDocument())
  })
})
