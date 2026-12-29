export function localToday(now = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function clockValue(value: string): string {
  const stamp = parseStamp(value);
  if (!stamp) return "";
  return `${String(stamp.getHours()).padStart(2, "0")}:${String(stamp.getMinutes()).padStart(2, "0")}`;
}

export function stampWithTime(day: string, clock: string): string {
  const cleanDay = day.trim();
  const cleanClock = clock.trim();
  if (!cleanDay) return "";
  if (!/^\d{2}:\d{2}$/.test(cleanClock)) return cleanDay;
  return `${cleanDay}T${cleanClock}:00`;
}

export function addHour(clock: string): string {
  const match = clock.trim().match(/^(\d{2}):(\d{2})$/);
  if (!match) return "";
  const hour = (Number(match[1]) + 1) % 24;
  return `${String(hour).padStart(2, "0")}:${match[2]}`;
}

export function timeLabel(value: string): string {
  const stamp = parseStamp(value);
  if (!stamp) return "";
  return stamp.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
}

export function timeRangeLabel(start: string, end: string): string {
  const from = timeLabel(start);
  if (!from) return "";
  const to = timeLabel(end);
  if (to && to !== from) return `${from} – ${to}`;
  return from;
}

function parseStamp(value: string): Date | null {
  const clean = value.trim();
  if (!clean || /^\d{4}-\d{2}-\d{2}$/.test(clean)) return null;
  const local = clean.match(/^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2})(?::(\d{2}))?$/);
  if (local) {
    return new Date(
      Number(local[1]),
      Number(local[2]) - 1,
      Number(local[3]),
      Number(local[4]),
      Number(local[5]),
      Number(local[6] ?? "0"),
    );
  }
  const stamp = new Date(clean);
  if (Number.isNaN(stamp.getTime())) return null;
  return stamp;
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
