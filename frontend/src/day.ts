export function localToday(now = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function localDay(value: string, now = new Date()): string {
  const clean = value.trim();
  if (!clean) return "";
  if (/^\d{4}-\d{2}-\d{2}$/.test(clean)) return clean;
  const stamp = new Date(clean);
  if (!Number.isNaN(stamp.getTime())) return localToday(stamp);
  if (clean.length >= 10 && /^\d{4}-\d{2}-\d{2}/.test(clean)) return clean.slice(0, 10);
  return localToday(now);
}

export function shiftDay(day: string, delta: number): string {
  const [year, month, date] = day.split("-").map(Number);
  const next = new Date(year, month - 1, date + delta);
  return localToday(next);
}

export function dayLabel(day: string, today: string): string {
  if (day === today) return "Today";
  if (day === shiftDay(today, 1)) return "Tomorrow";
  if (day === shiftDay(today, -1)) return "Yesterday";
  const [year, month, date] = day.split("-").map(Number);
  return new Date(year, month - 1, date).toLocaleDateString(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
  });
}

export function visibleOnDay(
  start: string,
  end: string,
  finished: string,
  selected: string,
  today: string,
  done: boolean,
): boolean {
  const from = start || today;
  const to = end || from;
  if (done) {
    if (selected >= from && selected <= to) return true;
    return finished !== "" && selected === finished;
  }
  if (selected >= from && selected <= to) return true;
  return selected === today && to < today;
}

export function monthCells(year: number, month: number, weekStartsOn: number): Array<string | ""> {
  const first = new Date(year, month, 1);
  const lead = (first.getDay() - weekStartsOn + 7) % 7;
  const count = new Date(year, month + 1, 0).getDate();
  const cells: Array<string | ""> = [];
  for (let i = 0; i < lead; i += 1) cells.push("");
  for (let day = 1; day <= count; day += 1) {
    cells.push(localToday(new Date(year, month, day)));
  }
  while (cells.length % 7 !== 0) cells.push("");
  return cells;
}

export function weekStart(): number {
  const locale = new Intl.Locale(navigator.language);
  const info = (locale as Intl.Locale & { weekInfo?: { firstDay?: number } }).weekInfo;
  if (info?.firstDay === 7) return 0;
  if (info?.firstDay) return info.firstDay;
  return 0;
}
