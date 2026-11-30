import { afterEach, describe, expect, it, vi } from "vitest";
import { sendChatFileBytes } from "./wails";

afterEach(() => {
  delete (window as { go?: unknown }).go;
});

describe("sendChatFileBytes", () => {
  it("sends a pasted image through the desktop binding instead of the browser room", async () => {
    const SendChatFileBytes = vi.fn().mockResolvedValue("file-1");
    (window as { go?: unknown }).go = {
      main: {
        App: {
          StartChatRoom: () => Promise.resolve({}),
          SendChatFileBytes,
        },
      },
    };
    const file = new File(["qr"], "image.png", { type: "image/png" });
    await expect(sendChatFileBytes("desktop-room", file, false, 0)).resolves.toBe("file-1");
    expect(SendChatFileBytes).toHaveBeenCalledTimes(1);
    const args = SendChatFileBytes.mock.calls[0];
    expect(args?.[0]).toBe("desktop-room");
    expect(args?.[1]).toBe("image.png");
    expect(args?.[2]).toBe("image/png");
    expect(typeof args?.[3]).toBe("string");
    expect(String(args?.[3]).length).toBeGreaterThan(0);
  });

  it("reports an unknown browser room only when the desktop app is absent", async () => {
    const file = new File(["a"], "a.txt", { type: "text/plain" });
    await expect(sendChatFileBytes("missing-room", file)).rejects.toThrow("Unknown room.");
  });
});
