import type { BillingAddress, BillingAddressResponse } from "../types"

export function toBillingAddress(response: BillingAddressResponse): BillingAddress {
  return {
    addressId: response.addressId ?? "",
    countryCode: response.countryCode ?? "",
    firstLine: response.firstLine ?? "",
    secondLine: response.secondLine ?? "",
    region: response.region ?? "",
    city: response.city ?? "",
    postalCode: response.postalCode ?? "",
    description: response.description ?? "",
    status: response.status ?? "",
  }
}
