"use client"

import { useMemo, useState } from "react"

import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import type { PaymentAddressCountrySelectProps } from "@/features/settings/components/billing/payment-address/interfaces"
import {
  PADDLE_COUNTRY_OPTIONS,
  paddleCountryOptionForCode,
  searchPaddleCountries,
  type PaddleCountryOption,
} from "@/features/settings/utils/billing/paddle-countries"

export function PaymentAddressCountrySelect({
  value,
  onChange,
  disabled = false,
}: PaymentAddressCountrySelectProps) {
  const [query, setQuery] = useState("")

  const selected = paddleCountryOptionForCode(value)

  const suggestions = useMemo<PaddleCountryOption[]>(() => {
    if (!query.trim()) return selected ? [selected] : []
    return searchPaddleCountries(query)
  }, [query, selected])

  return (
    <Combobox
      items={PADDLE_COUNTRY_OPTIONS}
      filteredItems={suggestions}
      value={selected}
      onValueChange={(option) => onChange(option?.code ?? "")}
      onInputValueChange={(next) => setQuery(next)}
      itemToStringLabel={(option) => option.label}
      itemToStringValue={(option) => option.code}
      isItemEqualToValue={(option, selectedOption) =>
        option?.code === selectedOption?.code
      }
      autoHighlight
      openOnInputClick={false}
      disabled={disabled}
    >
      <ComboboxInput placeholder="Search countries" disabled={disabled} />
      <ComboboxContent>
        <ComboboxEmpty>No countries match your search.</ComboboxEmpty>
        <ComboboxList>
          {(option: PaddleCountryOption) => (
            <ComboboxItem key={option.code} value={option}>
              {option.label}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxContent>
    </Combobox>
  )
}
