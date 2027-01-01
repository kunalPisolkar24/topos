export function toCount(value: number | string | undefined): number {
  const count = Number(value ?? 0)
  return Number.isFinite(count) ? count : 0
}
