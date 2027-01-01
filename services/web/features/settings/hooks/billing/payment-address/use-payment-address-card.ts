"use client"

import { useMemo, useState } from "react"

import type { UsePaymentAddressCardReturn } from "@/features/settings/hooks/billing/payment-address/interfaces"
import { usePaymentAddress } from "@/features/settings/hooks/billing/payment-address/use-payment-address"
import { usePaymentAddressUpdate } from "@/features/settings/hooks/billing/payment-address/use-payment-address-update"
import type { PaymentAddressFormValues } from "@/features/settings/schemas/types"
import { formatPaymentAddress } from "@/features/settings/utils/billing/format-payment-address"

export function usePaymentAddressCard(): UsePaymentAddressCardReturn {
  const { subscription, address, isPending, error, refetch, isRefetching } = usePaymentAddress()
  const { updateAddress, isUpdating, errorMessage, reset } = usePaymentAddressUpdate()
  const [isUpdateOpen, setIsUpdateOpen] = useState(false)

  const lines = useMemo(() => (address ? formatPaymentAddress(address) : []), [address])

  const canUpdate =
    Boolean(address) &&
    (subscription?.status === "active" || subscription?.status === "past_due")

  function openUpdate() {
    reset()
    setIsUpdateOpen(true)
  }

  function handleSubmit(values: PaymentAddressFormValues) {
    updateAddress(values, {
      onSuccess: () => setIsUpdateOpen(false),
    })
  }

  return {
    lines,
    address,
    canUpdate,
    isPending,
    error,
    refetch,
    isRefetching,
    isUpdateOpen,
    setIsUpdateOpen,
    openUpdate,
    handleSubmit,
    isUpdating,
    errorMessage,
  }
}
