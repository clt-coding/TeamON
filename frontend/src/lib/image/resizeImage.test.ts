import { afterEach, describe, expect, it, vi } from "vitest";
import { MAX_PHOTO_BYTES, PhotoError, resizeToDataUrl } from "./resizeImage";

const file = (type: string, size = 10) => new File([new Uint8Array(size)], "photo", { type });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("resizeToDataUrl", () => {
  it("rejects files that aren't PNG, JPG or WebP", async () => {
    await expect(resizeToDataUrl(file("image/gif"))).rejects.toMatchObject({ code: "type" });
  });

  it("rejects files over 5 MB", async () => {
    await expect(resizeToDataUrl(file("image/png", MAX_PHOTO_BYTES + 1))).rejects.toBeInstanceOf(PhotoError);
  });

  it("reports a file it can't decode", async () => {
    vi.stubGlobal("createImageBitmap", vi.fn().mockRejectedValue(new Error("bad")));
    await expect(resizeToDataUrl(file("image/jpeg"))).rejects.toMatchObject({ code: "read" });
  });

  it("scales the longer side down to maxSize", async () => {
    const close = vi.fn();
    vi.stubGlobal("createImageBitmap", vi.fn().mockResolvedValue({ width: 2000, height: 1000, close }));
    const drawImage = vi.fn();
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({ drawImage } as never);
    vi.spyOn(HTMLCanvasElement.prototype, "toDataURL").mockReturnValue("data:image/webp;base64,X");

    await expect(resizeToDataUrl(file("image/png"), 500)).resolves.toBe("data:image/webp;base64,X");
    expect(drawImage).toHaveBeenCalledWith(expect.anything(), 0, 0, 500, 250);
    expect(HTMLCanvasElement.prototype.toDataURL).toHaveBeenCalledWith("image/webp", 0.85);
    expect(close).toHaveBeenCalled();
  });
});
