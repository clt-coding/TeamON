/** Photo types a player can upload. */
export const PHOTO_TYPES = ["image/png", "image/jpeg", "image/webp"];

/** Largest photo file accepted before resizing. */
export const MAX_PHOTO_BYTES = 5 * 1024 * 1024;

export type PhotoErrorCode = "type" | "size" | "read";

export class PhotoError extends Error {
  readonly code: PhotoErrorCode;

  constructor(code: PhotoErrorCode) {
    super(`photo_${code}`);
    this.code = code;
  }
}

/**
 * Scales a photo down so its longer side is at most `maxSize` px and returns
 * it as a WebP data URL, small enough to keep in the profile (avatar_url).
 */
export async function resizeToDataUrl(file: File, maxSize = 512): Promise<string> {
  if (!PHOTO_TYPES.includes(file.type)) throw new PhotoError("type");
  if (file.size > MAX_PHOTO_BYTES) throw new PhotoError("size");

  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file);
  } catch {
    throw new PhotoError("read");
  }

  const scale = Math.min(1, maxSize / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  const context = canvas.getContext("2d");
  if (!context) {
    bitmap.close();
    throw new PhotoError("read");
  }
  context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  return canvas.toDataURL("image/webp", 0.85);
}
