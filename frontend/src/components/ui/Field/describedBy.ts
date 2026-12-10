/** aria props that tie a control to its hint and error. */
export function describedBy(id: string, hint?: string, error?: string) {
  const ids = [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(" ");
  return {
    "aria-invalid": Boolean(error),
    "aria-describedby": ids || undefined,
  };
}
