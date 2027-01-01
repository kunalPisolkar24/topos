export function appendTextWithLimit(current: string, text: string, maxLength: number): string {
  const separator = current && text ? "\n\n" : ""
  return `${current}${separator}${text}`.slice(0, maxLength)
}
