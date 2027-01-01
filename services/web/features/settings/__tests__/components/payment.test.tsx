import { act } from "react"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  isMobile: false,
  dialogProps: null as Record<string, unknown> | null,
  drawerProps: null as Record<string, unknown> | null,
}))

vi.mock("@/hooks/use-mobile", () => ({ useIsMobile: () => h.isMobile }))

vi.mock("@/components/ui/dialog", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Dialog: (props: Record<string, unknown>) => {
      h.dialogProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DialogContent: passthrough("div"),
    DialogHeader: passthrough("div"),
    DialogFooter: passthrough("div"),
    DialogTitle: passthrough("h2"),
    DialogDescription: passthrough("p"),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
  }
})

import { PaymentAddressCountrySelect } from "@/features/settings/components/billing/payment-address/payment-address-country-select"
import { PaymentAddressDetails } from "@/features/settings/components/billing/payment-address/payment-address-details"
import { PaymentAddressDialog } from "@/features/settings/components/billing/payment-address/payment-address-dialog"
import { PaymentAddressForm } from "@/features/settings/components/billing/payment-address/payment-address-form"
import type { PaymentAddressFormValues } from "@/features/settings/schemas/types"
import { paddleCountryOptionForCode, searchPaddleCountries } from "@/features/settings/utils/billing/paddle-countries"

const initials: PaymentAddressFormValues = {
  firstLine: "12 Analytical Way",
  secondLine: "",
  region: "CA",
  city: "San Francisco",
  postalCode: "94105",
  countryCode: "US",
}

beforeEach(() => {
  h.isMobile = false
  h.dialogProps = null
  h.drawerProps = null
})

describe("PaymentAddressDetails", () => {
  it("renders lines with first line emphasized", () => {
    render(<PaymentAddressDetails lines={["12 Analytical Way", "San Francisco, CA 94105", "United States"]} />)
    expect(screen.getByText("12 Analytical Way")).toBeInTheDocument()
    expect(screen.getByText("San Francisco, CA 94105")).toBeInTheDocument()
    expect(screen.getByText("United States")).toBeInTheDocument()
  })
})

describe("PaymentAddressCountrySelect", () => {
  it("shows selected country label for a known code", async () => {
    render(<PaymentAddressCountrySelect value="US" onChange={vi.fn()} />)
    const input = screen.getByPlaceholderText("Search countries")
    await waitFor(() => expect(input).toHaveValue(paddleCountryOptionForCode("US")?.label))
  })

  it("searching filters suggestions and selecting emits the country code", async () => {
    const onChange = vi.fn()
    render(<PaymentAddressCountrySelect value="" onChange={onChange} />)
    const input = screen.getByPlaceholderText("Search countries")
    await userEvent.click(input)
    await userEvent.type(input, "germany")
    const germany = searchPaddleCountries("germany")[0]
    expect(germany?.code).toBe("DE")
    const option = await screen.findByRole("option", { name: germany.label })
    await userEvent.click(option)
    await waitFor(() => expect(onChange).toHaveBeenCalledWith("DE"))
  })

  it("no-match search shows the empty message", async () => {
    render(<PaymentAddressCountrySelect value="" onChange={vi.fn()} />)
    const input = screen.getByPlaceholderText("Search countries")
    await userEvent.click(input)
    await userEvent.type(input, "zzzznope")
    expect(await screen.findByText("No countries match your search.")).toBeInTheDocument()
  })

  it("disabled disables the input; unknown code shows empty value", () => {
    render(<PaymentAddressCountrySelect value="XX" onChange={vi.fn()} disabled />)
    const input = screen.getByPlaceholderText("Search countries")
    expect(input).toBeDisabled()
    expect(input).toHaveValue("")
  })
})

describe("PaymentAddressForm", () => {
  it("edit city and save submits full values including country; cancel wired", async () => {
    const onSubmit = vi.fn()
    const onCancel = vi.fn()
    render(
      <PaymentAddressForm
        initialValues={initials}
        onSubmit={onSubmit}
        onCancel={onCancel}
        isPending={false}
        errorMessage={null}
        isMobile={false}
      />,
    )
    const city = screen.getByLabelText("City")
    await userEvent.clear(city)
    await userEvent.type(city, "Oakland")
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    await waitFor(() =>
      expect(onSubmit).toHaveBeenCalledWith(
        { ...initials, city: "Oakland", countryCode: "US" },
        expect.anything(),
      ),
    )
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(onCancel).toHaveBeenCalledTimes(1)
  })

  it("invalid country code blocks submit with validation message", async () => {
    const onSubmit = vi.fn()
    render(
      <PaymentAddressForm
        initialValues={{ ...initials, countryCode: "" }}
        onSubmit={onSubmit}
        onCancel={vi.fn()}
        isPending={false}
        errorMessage={null}
        isMobile={false}
      />,
    )
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    expect(await screen.findByText("Select a country")).toBeInTheDocument()
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it("pending disables fields and buttons with Saving label; error pill shows", () => {
    render(
      <PaymentAddressForm
        initialValues={initials}
        onSubmit={vi.fn()}
        onCancel={vi.fn()}
        isPending
        errorMessage="address save failed"
        isMobile
      />,
    )
    expect(screen.getByText("address save failed")).toBeInTheDocument()
    expect(screen.getByLabelText("City")).toBeDisabled()
    expect(screen.getByPlaceholderText("Search countries")).toBeDisabled()
    expect(screen.getByRole("button", { name: /Saving/ })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled()
  })
})

describe("PaymentAddressDialog", () => {
  it("desktop: pending blocks open-change; form cancel forwards close", async () => {
    const onOpenChange = vi.fn()
    const { rerender } = render(
      <PaymentAddressDialog
        open
        onOpenChange={onOpenChange}
        initialValues={initials}
        onSubmit={vi.fn()}
        isPending={false}
        errorMessage={null}
      />,
    )
    expect(screen.getByText("Update payment address")).toBeInTheDocument()
    expect(screen.getByText("Address used for subscription billing.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
    onOpenChange.mockClear()
    const captured = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => captured(true))
    expect(onOpenChange).toHaveBeenCalledWith(true)

    onOpenChange.mockClear()
    rerender(
      <PaymentAddressDialog
        open
        onOpenChange={onOpenChange}
        initialValues={initials}
        onSubmit={vi.fn()}
        isPending
        errorMessage={null}
      />,
    )
    const capturedPending = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => capturedPending(false))
    expect(onOpenChange).not.toHaveBeenCalled()
  })

  it("mobile renders drawer variant with form wired to submit", async () => {
    h.isMobile = true
    const onSubmit = vi.fn()
    render(
      <PaymentAddressDialog
        open
        onOpenChange={vi.fn()}
        initialValues={initials}
        onSubmit={onSubmit}
        isPending={false}
        errorMessage={null}
      />,
    )
    expect(h.drawerProps?.open).toBe(true)
    fireEvent.change(screen.getByLabelText("City"), { target: { value: "Fresno" } })
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    await waitFor(() =>
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({ city: "Fresno" }),
        expect.anything(),
      ),
    )
  })
})
