const MAX_DISPLAY_TITLE_RUNES = 50

export function displayTitle(title: string): string {
  const runes = [...title]
  return runes.length > MAX_DISPLAY_TITLE_RUNES
    ? `${runes.slice(0, MAX_DISPLAY_TITLE_RUNES).join("")}…`
    : title
}
