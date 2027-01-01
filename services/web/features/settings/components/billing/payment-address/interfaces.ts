import type { PaymentAddressFormValues } from "@/features/settings/schemas/types"

export interface PaymentAddressDetailsProps {
  lines: string[]
}

export interface PaymentAddressCountrySelectProps {
  value: string
  onChange: (code: string) => void
  disabled?: boolean
}

export interface PaymentAddressFormProps {
  initialValues: PaymentAddressFormValues
  onSubmit: (values: PaymentAddressFormValues) => void
  onCancel: () => void
  isPending: boolean
  errorMessage: string | null
  isMobile: boolean
}

export interface PaymentAddressDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  initialValues: PaymentAddressFormValues
  onSubmit: (values: PaymentAddressFormValues) => void
  isPending: boolean
  errorMessage: string | null
}
