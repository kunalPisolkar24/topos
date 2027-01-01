export function initialsOf(name: string) {
  return name
    .split(" ")
    .map((part) => part[0])
    .join("");
}
