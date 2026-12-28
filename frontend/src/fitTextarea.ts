export function fitTextarea(field: HTMLTextAreaElement, maxHeight: number, minHeight = 0): void {
  field.style.height = "auto";
  const next = Math.min(Math.max(field.scrollHeight, minHeight), maxHeight);
  field.style.height = `${next}px`;
  field.style.overflowY = field.scrollHeight > maxHeight ? "auto" : "hidden";
}
