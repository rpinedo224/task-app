import { describe, expect, it } from "vitest";
import { fitTextarea } from "./fitTextarea";

describe("fitTextarea", () => {
  it("grows with content and caps at the max height", () => {
    const field = document.createElement("textarea");
    Object.defineProperty(field, "scrollHeight", { configurable: true, value: 48 });
    fitTextarea(field, 120, 78);
    expect(field.style.height).toBe("78px");
    expect(field.style.overflowY).toBe("hidden");

    Object.defineProperty(field, "scrollHeight", { configurable: true, value: 96 });
    fitTextarea(field, 120, 78);
    expect(field.style.height).toBe("96px");
    expect(field.style.overflowY).toBe("hidden");

    Object.defineProperty(field, "scrollHeight", { configurable: true, value: 200 });
    fitTextarea(field, 120, 78);
    expect(field.style.height).toBe("120px");
    expect(field.style.overflowY).toBe("auto");
  });
});
