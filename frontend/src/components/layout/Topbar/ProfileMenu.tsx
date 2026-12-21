import { Fragment, useEffect, useId, useRef, useState } from "react";
import type { KeyboardEvent } from "react";
import { useNavigate } from "react-router";
import { useAuth } from "../../../context/AuthContext";
import { useMyStatus } from "../../../context/StatusContext";
import { useTranslation } from "../../../i18n";
import { STATUS_OPTIONS, statusLabelKey } from "../../../lib/status";
import { ROUTES } from "../../../routes";
import type { UserStatus } from "../../../types";
import { Icon } from "../../ui/Icon";
import { StatusIcon } from "../../ui/StatusIcon";
import { cx } from "../../../utils/cx";
import styles from "./ProfileMenu.module.css";

/** Moves focus within `list` by arrow, Home and End keys; true when handled. */
function moveFocus(event: KeyboardEvent, list: HTMLElement[]) {
  const index = list.indexOf(document.activeElement as HTMLElement);
  const focusAt = (i: number) => list[(i + list.length) % list.length]?.focus();
  switch (event.key) {
    case "ArrowDown":
      focusAt(index + 1);
      return true;
    case "ArrowUp":
      focusAt(index - 1);
      return true;
    case "Home":
      focusAt(0);
      return true;
    case "End":
      focusAt(list.length - 1);
      return true;
    default:
      return false;
  }
}

/** Focuses the picked status in the sub-menu, or its first option. */
function focusPickedStatus(menu: HTMLElement | null) {
  const items = Array.from(menu?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? []);
  (items.find((item) => item.getAttribute("aria-checked") === "true") ?? items[0])?.focus();
}

export function ProfileMenu({ username, image }: { username: string; image: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { signOut } = useAuth();
  const { status, selectedStatus, setStatus } = useMyStatus();
  const [open, setOpen] = useState(false);
  const [statusOpen, setStatusOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const statusItemRef = useRef<HTMLButtonElement>(null);
  const statusMenuRef = useRef<HTMLDivElement>(null);
  const focusStatusMenu = useRef(false);
  const menuId = useId();
  const statusMenuId = useId();
  const statusLabel = t(statusLabelKey(status));

  const mainItems = () =>
    Array.from(menuRef.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? []);
  const statusItems = () =>
    Array.from(
      statusMenuRef.current?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? [],
    );

  useEffect(() => {
    if (!open) return;
    mainItems()[0]?.focus();
    const onPointerDown = (event: MouseEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) close();
    };
    document.addEventListener("mousedown", onPointerDown);
    return () => document.removeEventListener("mousedown", onPointerDown);
  }, [open]);

  useEffect(() => {
    if (!statusOpen || !focusStatusMenu.current) return;
    focusStatusMenu.current = false;
    focusPickedStatus(statusMenuRef.current);
  }, [statusOpen]);

  function close(returnFocus = false) {
    setOpen(false);
    setStatusOpen(false);
    if (returnFocus) triggerRef.current?.focus();
  }

  function openStatusMenu(withFocus: boolean) {
    if (statusOpen) {
      // Already open from hovering: a click or → still moves focus in.
      if (withFocus) focusPickedStatus(statusMenuRef.current);
      return;
    }
    focusStatusMenu.current = withFocus;
    setStatusOpen(true);
  }

  function closeStatusMenu() {
    setStatusOpen(false);
    statusItemRef.current?.focus();
  }

  function go(path: string) {
    close();
    navigate(path);
  }

  function pickStatus(next: UserStatus) {
    setStatus(next);
    close(true);
  }

  async function handleSignOut() {
    close();
    await signOut();
    navigate(ROUTES.getStarted);
  }

  function handleMenuKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (moveFocus(event, mainItems())) {
      setStatusOpen(false);
    } else if (event.key === "ArrowRight" && document.activeElement === statusItemRef.current) {
      openStatusMenu(true);
    } else if (event.key === "Escape") {
      close(true);
    } else if (event.key === "Tab") {
      close();
      return;
    } else {
      return;
    }
    event.preventDefault();
  }

  function handleStatusMenuKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === "Tab") return;
    event.stopPropagation();
    if (moveFocus(event, statusItems())) {
      // handled
    } else if (event.key === "ArrowLeft" || event.key === "Escape") {
      closeStatusMenu();
    } else {
      return;
    }
    event.preventDefault();
  }

  return (
    <div className={styles.root} ref={rootRef}>
      <button
        ref={triggerRef}
        type="button"
        className={styles.trigger}
        aria-label={t("topbar.profileMenu", { name: username })}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        onClick={() => (open ? close() : setOpen(true))}
        onKeyDown={(event) => {
          if (event.key === "ArrowDown" && !open) {
            event.preventDefault();
            setOpen(true);
          }
        }}
      >
        <img src={image} alt="" />
        <span className={styles.statusBadge} title={statusLabel}>
          <StatusIcon status={status} size={12} />
        </span>
      </button>

      {open && (
        <div
          ref={menuRef}
          id={menuId}
          role="menu"
          aria-label={t("topbar.profileMenu", { name: username })}
          className={styles.menu}
          onKeyDown={handleMenuKeyDown}
        >
          <div
            className={styles.statusGroup}
            onMouseEnter={() => openStatusMenu(false)}
            onMouseLeave={() => setStatusOpen(false)}
          >
            <button
              ref={statusItemRef}
              type="button"
              role="menuitem"
              tabIndex={-1}
              aria-label={t("menu.changeStatus", { status: statusLabel })}
              aria-haspopup="menu"
              aria-expanded={statusOpen}
              aria-controls={statusOpen ? statusMenuId : undefined}
              className={styles.item}
              onClick={() => openStatusMenu(true)}
            >
              <span className={styles.itemIcon}>
                <StatusIcon status={status} size={10} />
              </span>
              <span className={styles.itemText}>{statusLabel}</span>
              <span className={styles.submenuArrow} aria-hidden="true">
                <Icon name="chevron" size={14} />
              </span>
            </button>

            {statusOpen && (
              <div
                ref={statusMenuRef}
                id={statusMenuId}
                role="menu"
                aria-label={t("menu.statusOptions")}
                className={styles.statusMenu}
                onKeyDown={handleStatusMenuKeyDown}
              >
                {STATUS_OPTIONS.map(({ value, labelKey, hintKey }, index) => (
                  <Fragment key={value}>
                    <button
                      type="button"
                      role="menuitemradio"
                      tabIndex={-1}
                      aria-checked={selectedStatus === value}
                      className={styles.item}
                      onClick={() => pickStatus(value)}
                    >
                      <span className={styles.itemIcon}>
                        <StatusIcon status={value} size={10} />
                      </span>
                      <span className={styles.itemText}>
                        {t(labelKey)}
                        {hintKey && <small>{t(hintKey)}</small>}
                      </span>
                    </button>
                    {index === 0 && <hr role="separator" />}
                  </Fragment>
                ))}
              </div>
            )}
          </div>

          <button
            type="button"
            role="menuitem"
            tabIndex={-1}
            className={styles.item}
            onClick={() => go(ROUTES.myProfile)}
          >
            <span className={styles.itemIcon}>
              <Icon name="user" size={16} />
            </span>
            <span className={styles.itemText}>{t("menu.profile")}</span>
          </button>
          <button
            type="button"
            role="menuitem"
            tabIndex={-1}
            className={styles.item}
            onClick={() => go(ROUTES.settings)}
          >
            <span className={styles.itemIcon}>
              <Icon name="settings" size={16} />
            </span>
            <span className={styles.itemText}>{t("menu.settings")}</span>
          </button>
          <hr role="separator" />
          <button
            type="button"
            role="menuitem"
            tabIndex={-1}
            className={cx(styles.item, styles.danger)}
            onClick={handleSignOut}
          >
            <span className={styles.itemIcon}>
              <Icon name="logout" size={16} />
            </span>
            <span className={styles.itemText}>{t("topbar.logout")}</span>
          </button>
        </div>
      )}
    </div>
  );
}
