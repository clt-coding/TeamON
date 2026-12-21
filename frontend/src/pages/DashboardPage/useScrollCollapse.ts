import { useEffect, useState, type RefObject } from "react";

/** Scrolled past this many pixels, the header turns compact. */
export const COLLAPSE_AT = 80;
/** Back above this many pixels, it returns to full size (gap avoids flicker). */
export const EXPAND_AT = 16;
/**
 * Compacting frees roughly 120px, which can shorten how far the page scrolls.
 * Only compact when there is enough room left that the scroll position
 * can't clamp back under EXPAND_AT and toggle the header in a loop.
 */
export const MIN_SCROLL_RANGE = 240;

interface ScrollState {
  offset: number;
  range: number;
}

function readScroll(element: HTMLElement | null): ScrollState {
  const root = document.documentElement;
  const page: ScrollState = {
    offset: window.scrollY,
    range: root.scrollHeight - window.innerHeight,
  };
  if (!element) return page;
  const own: ScrollState = {
    offset: element.scrollTop,
    range: element.scrollHeight - element.clientHeight,
  };
  // Desktop scrolls the list itself, phones scroll the page: only one moves at a time.
  return own.offset >= page.offset ? own : page;
}

/**
 * Whether the user has scrolled the list down far enough to compact the header.
 * Watches both `scrollRef` (desktop list scroller) and the window (phones).
 */
export function useScrollCollapse(scrollRef: RefObject<HTMLElement | null>): boolean {
  const [collapsed, setCollapsed] = useState(false);

  useEffect(() => {
    const element = scrollRef.current;
    let frame = 0;

    const update = () => {
      frame = 0;
      const { offset, range } = readScroll(element);
      setCollapsed((current) => {
        if (current) return offset > EXPAND_AT;
        return offset > COLLAPSE_AT && range >= MIN_SCROLL_RANGE;
      });
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(update);
    };

    element?.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);
    update();
    return () => {
      element?.removeEventListener("scroll", schedule);
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", schedule);
      if (frame) cancelAnimationFrame(frame);
    };
  }, [scrollRef]);

  return collapsed;
}
