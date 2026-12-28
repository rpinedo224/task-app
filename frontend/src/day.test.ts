import { describe, expect, it } from "vitest";
import { dayLabel, localDay, shiftDay, visibleOnDay } from "./day";

describe("day helpers", () => {
  it("converts RFC3339 values to the local calendar day", () => {
    const stamp = "2026-12-26T07:00:00Z";
    expect(localDay(stamp, new Date("2026-12-25T12:00:00"))).toBe(localDay(stamp));
  });

  it("labels today, tomorrow, and yesterday", () => {
    expect(dayLabel("2026-12-25", "2026-12-25")).toBe("Today");
    expect(dayLabel("2026-12-26", "2026-12-25")).toBe("Tomorrow");
    expect(dayLabel("2026-12-24", "2026-12-25")).toBe("Yesterday");
  });

  it("carries unfinished overdue tasks onto today only", () => {
    expect(visibleOnDay("2026-12-23", "2026-12-23", "", "2026-12-25", "2026-12-25", false)).toBe(true);
    expect(visibleOnDay("2026-12-23", "2026-12-23", "", "2026-12-26", "2026-12-25", false)).toBe(false);
    expect(visibleOnDay("2026-12-23", "2026-12-23", "", "2026-12-23", "2026-12-25", false)).toBe(true);
  });

  it("keeps done tasks visible across their date range", () => {
    expect(visibleOnDay("2026-12-26", "2026-12-26", "2026-12-25", "2026-12-26", "2026-12-25", true)).toBe(true);
    expect(visibleOnDay("2026-12-23", "2026-12-23", "2026-12-25", "2026-12-25", "2026-12-25", true)).toBe(true);
    expect(visibleOnDay("2026-12-21", "2026-12-23", "2026-12-22", "2026-12-23", "2026-12-25", true)).toBe(true);
    expect(visibleOnDay("2026-12-28", "2027-01-01", "2026-12-28", "2026-12-28", "2026-12-28", true)).toBe(true);
    expect(visibleOnDay("2026-12-28", "2027-01-01", "2026-12-28", "2026-12-30", "2026-12-28", true)).toBe(true);
    expect(visibleOnDay("2026-12-28", "2027-01-01", "2026-12-28", "2027-01-02", "2026-12-28", true)).toBe(false);
  });

  it("shifts calendar days", () => {
    expect(shiftDay("2026-12-25", 1)).toBe("2026-12-26");
  });
});
