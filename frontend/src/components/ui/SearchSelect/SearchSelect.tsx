import { useEffect, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import { cx } from "../../../utils/cx";
import { Icon } from "../Icon";
import styles from "./SearchSelect.module.css";

export interface SelectOption {
  value: string;
  label: string;
}

interface BaseProps {
  /** Id of the trigger button, so a <label htmlFor> names it. */
  id: string;
  options: SelectOption[];
  /** Trigger text when nothing is picked. */
  placeholder: string;
  /** Shows a search box above the options (default true). */
  searchable?: boolean;
  /** Label and placeholder of the search box. */
  searchLabel?: string;
  /** Shown when the search matches nothing. */
  noResults?: string;
  /** Smaller look, for the sidebar filters. */
  compact?: boolean;
  invalid?: boolean;
  /** Ids of the hint / error, for aria-describedby. */
  describedBy?: string;
  /** Ids of the labels, for aria-labelledby (instead of a <label htmlFor>). */
  labelledBy?: string;
}

interface SingleProps extends BaseProps {
  multiple?: false;
  value: string;
  onChange: (value: string) => void;
}

interface MultipleProps extends BaseProps {
  multiple: true;
  value: string[];
  onChange: (value: string[]) => void;
  /** Trigger text when more than 3 are picked, e.g. "Wybrano: 5". */
  countLabel: (count: number) => string;
  /** Most options that can be picked; picking one more is blocked and shows `maxMessage`. */
  max?: number;
  /** Shown in the panel when a pick over `max` is blocked. */
  maxMessage?: string;
}

export type SearchSelectProps = SingleProps | MultipleProps;

/** Lowercases and strips accents, so "wegierski" matches "Węgierski" and "francais" matches "Français". */
function foldForSearch(text: string): string {
  return text
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase()
    .replace(/ł/g, "l");
}

/** Moves focus between the options with the arrow, Home and End keys. */
function moveFocus(event: ReactKeyboardEvent<HTMLElement>) {
  const items = [...event.currentTarget.querySelectorAll<HTMLElement>("button, input[type=checkbox]")];
  const index = items.indexOf(document.activeElement as HTMLElement);
  const next = {
    ArrowDown: index + 1,
    ArrowUp: index - 1,
    Home: 0,
    End: items.length - 1,
  }[event.key];
  if (next === undefined) return;
  event.preventDefault();
  items[Math.min(Math.max(next, 0), items.length - 1)]?.focus();
}

/**
 * Dropdown with an optional search box. Single mode picks one option and
 * closes; multiple mode shows a checkbox per option.
 */
export function SearchSelect(props: SearchSelectProps) {
  const {
    id,
    options,
    placeholder,
    searchable = true,
    searchLabel = "",
    noResults = "",
    compact,
    invalid,
    describedBy,
    labelledBy,
  } = props;
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  // Set when a pick over `max` was blocked; cleared once there is room again or the panel closes.
  const [overLimit, setOverLimit] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const listRef = useRef<HTMLUListElement>(null);

  // A single value counts as picked only if it is one of the options ("" may be one, e.g. "any").
  const selected = props.multiple
    ? props.value
    : options.some((option) => option.value === props.value)
      ? [props.value]
      : [];

  function close(focusTrigger = false) {
    setOpen(false);
    setQuery("");
    setOverLimit(false);
    if (focusTrigger) triggerRef.current?.focus();
  }

  // Close on a click outside or Escape.
  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) {
        setOpen(false);
        setQuery("");
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        // Tell an enclosing modal this Esc only closed the dropdown.
        event.preventDefault();
        setOpen(false);
        setQuery("");
        triggerRef.current?.focus();
      }
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  // Without a search box, opening moves focus to the picked option (or the first).
  useEffect(() => {
    if (!open || searchable) return;
    const list = listRef.current;
    (list?.querySelector<HTMLElement>("[aria-pressed=true]") ?? list?.querySelector<HTMLElement>("button, input"))?.focus();
  }, [open, searchable]);

  const needle = foldForSearch(query.trim());
  const matches = options.filter((option) => foldForSearch(option.label).includes(needle));
  // In multiple mode, picked options come first (sort is stable).
  const visible = props.multiple
    ? [...matches].sort((a, b) => Number(selected.includes(b.value)) - Number(selected.includes(a.value)))
    : matches;

  function pick(value: string) {
    if (props.multiple) {
      if (props.value.includes(value)) {
        setOverLimit(false);
        props.onChange(props.value.filter((item) => item !== value));
      } else if (props.max !== undefined && props.value.length >= props.max) {
        setOverLimit(true);
      } else {
        props.onChange([...props.value, value]);
      }
    } else {
      props.onChange(value);
      close(true);
    }
  }

  const labels = options.filter((option) => selected.includes(option.value)).map((option) => option.label);
  const summary =
    labels.length === 0
      ? placeholder
      : props.multiple && labels.length > 3
        ? props.countLabel(labels.length)
        : labels.join(", ");

  return (
    <div className={cx(styles.root, compact && styles.compact)} ref={rootRef}>
      <button
        ref={triggerRef}
        id={id}
        type="button"
        className={cx(styles.trigger, open && styles.open, labels.length === 0 && styles.placeholder)}
        aria-expanded={open}
        aria-controls={`${id}-panel`}
        aria-invalid={invalid}
        aria-describedby={describedBy}
        aria-labelledby={labelledBy && `${labelledBy} ${id}-value`}
        onClick={() => (open ? close() : setOpen(true))}
      >
        <span id={`${id}-value`}>{summary}</span>
        <Icon name="chevron" size={14} />
      </button>

      {open && (
        <div className={styles.panel} id={`${id}-panel`}>
          {searchable && (
            <label className={styles.search}>
              <Icon name="search" size={14} />
              <input
                autoFocus
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                onKeyDown={(event) => {
                  // Enter picks the first match instead of submitting the form.
                  if (event.key === "Enter") {
                    event.preventDefault();
                    if (visible[0]) pick(visible[0].value);
                  }
                }}
                placeholder={searchLabel}
                aria-label={searchLabel}
              />
            </label>
          )}

          {props.multiple && overLimit && props.maxMessage && (
            <p className={styles.limit} role="alert">
              {props.maxMessage}
            </p>
          )}

          {visible.length === 0 ? (
            <p className={styles.none}>{noResults}</p>
          ) : (
            <ul className={styles.list} ref={listRef} onKeyDown={moveFocus}>
              {visible.map((option) => (
                <li key={option.value}>
                  {props.multiple ? (
                    <label className={styles.item}>
                      <input
                        type="checkbox"
                        checked={selected.includes(option.value)}
                        onChange={() => pick(option.value)}
                      />
                      {option.label}
                    </label>
                  ) : (
                    <button
                      type="button"
                      className={cx(styles.item, selected.includes(option.value) && styles.active)}
                      aria-pressed={selected.includes(option.value)}
                      onClick={() => pick(option.value)}
                    >
                      {option.label}
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
