import { AuthedFetchError } from "@/features/settings/services/query-fetcher"

export function updateProfileErrorMessage(error: unknown): string | null {
  if (!error) return null
  if (error instanceof AuthedFetchError && error.code === "invalid_argument") {
    return "Please check your first and last name and try again."
  }
  return "Unable to save your profile. Please try again."
}
