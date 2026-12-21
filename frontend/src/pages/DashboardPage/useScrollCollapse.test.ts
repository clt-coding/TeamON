import { act, renderHook } from "@testing-library/react";
import { COLLAPSE_AT, EXPAND_AT, MIN_SCROLL_RANGE, useScrollCollapse } from "./useScrollCollapse";

function makeScroller(scrollHeight: number, clientHeight = 500) {
  const element = document.createElement("div");
  Object.defineProperty(element, "scrollHeight", { value: scrollHeight });
  Object.defineProperty(element, "clientHeight", { value: clientHeight });
  return element;
}

function scrollTo(element: HTMLElement, top: number) {
  act(() => {
    element.scrollTop = top;
    element.dispatchEvent(new Event("scroll"));
  });
}

describe("useScrollCollapse", () => {
  beforeEach(() => {
    vi.spyOn(window, "requestAnimationFrame").mockImplementation((callback) => {
      callback(0);
      return 0;
    });
  });
  afterEach(() => vi.restoreAllMocks());

  it("compacts after scrolling down and expands back near the top", () => {
    const element = makeScroller(500 + MIN_SCROLL_RANGE + 100);
    const { result } = renderHook(() => useScrollCollapse({ current: element }));
    expect(result.current).toBe(false);

    scrollTo(element, COLLAPSE_AT + 1);
    expect(result.current).toBe(true);

    // Between the two thresholds it keeps its state.
    scrollTo(element, EXPAND_AT + 1);
    expect(result.current).toBe(true);

    scrollTo(element, EXPAND_AT);
    expect(result.current).toBe(false);
  });

  it("stays full size when the list is too short to scroll comfortably", () => {
    const element = makeScroller(500 + MIN_SCROLL_RANGE - 1);
    const { result } = renderHook(() => useScrollCollapse({ current: element }));
    scrollTo(element, COLLAPSE_AT + 50);
    expect(result.current).toBe(false);
  });
});
