import { vi } from "vitest";

export function mockMediaPlatform(os: "macos" | "windows"): void {
  const windows = os === "windows";
  vi.spyOn(navigator, "platform", "get").mockReturnValue(windows ? "Win32" : "MacIntel");
  vi.spyOn(navigator, "userAgent", "get").mockReturnValue(
    windows ? "Mozilla/5.0 (Windows NT 10.0; Win64; x64)" : "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
  );
}
