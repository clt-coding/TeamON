/**
 * Avatar upload. The server crops the picked square, turns phone photos
 * upright, scales to AVATAR_LIMITS.size and stores a new JPEG (without the
 * photo's EXIF data, e.g. its location). Needs a finished registration.
 */
import { ApiError, apiCall, apiUrl } from "./client";

/** The API's limits (backend/internal/service/avatar_service.go). */
export const AVATAR_LIMITS = {
  /** Bytes of the uploaded file (10 MB). */
  maxBytes: 10 * 1024 * 1024,
  /** Pixels of the uploaded image (25 megapixels). */
  maxPixels: 25_000_000,
  /** The shortest crop side, in pixels. */
  minCropSize: 64,
  /** Width and height of the stored avatar. */
  size: 512,
  /** For <input type="file" accept=…>. */
  types: ["image/jpeg", "image/png", "image/webp", "image/gif"],
} as const;

/**
 * The square to keep, in pixels of the image as the browser shows it
 * (naturalWidth × naturalHeight, already turned upright) — what crop
 * components such as react-easy-crop call croppedAreaPixels. Fractions are
 * rounded; width and height may differ by a pixel or two.
 */
export interface AvatarCrop {
  x: number;
  y: number;
  width: number;
  height: number;
}

/**
 * Makes the image the signed-in player's avatar and returns its full URL
 * (also in their profile's avatarUrl from now on). Without a crop the
 * largest centered square is kept. Throws ApiError:
 * - "image_too_large" (413): over 10 MB or 25 megapixels (a file too big is
 *   refused here, before uploading);
 * - "unsupported_image" (415): not a JPEG, PNG, WebP or GIF (e.g. HEIC);
 * - "invalid_field" (400) with field "crop" (or "x", "y"…): the crop isn't a
 *   square inside the image, or is smaller than AVATAR_LIMITS.minCropSize.
 */
export async function uploadAvatar(image: Blob, crop?: AvatarCrop, signal?: AbortSignal): Promise<string> {
  if (image.size > AVATAR_LIMITS.maxBytes) {
    throw new ApiError(413, "image_too_large", "the image is too large: at most 10 MB");
  }
  const form = new FormData();
  if (crop) {
    form.set("x", String(crop.x));
    form.set("y", String(crop.y));
    form.set("width", String(crop.width));
    form.set("height", String(crop.height));
  }
  form.set("image", image, image instanceof File ? image.name : "avatar");

  const res = await apiCall<{ avatarUrl: string }>("/api/v1/me/avatar", { method: "PUT", body: form, signal });
  return apiUrl(res.avatarUrl);
}

/** Removes the signed-in player's avatar (avatarUrl becomes null). */
export async function deleteAvatar(signal?: AbortSignal): Promise<void> {
  await apiCall<void>("/api/v1/me/avatar", { method: "DELETE", signal });
}
