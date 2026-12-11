import { useEffect, useId, useRef, useState } from "react";
import type { KeyboardEvent } from "react";
import { useNavigate } from "react-router";
import { useAuth } from "../../../context/AuthContext";
import { useTranslation } from "../../../i18n";
import { ROUTES } from "../../../routes";
import styles from "./ProfileMenu.module.css";

// TODO(#67): show the real status once the backend status handler exists.
function StatusDot() {
  const { t } = useTranslation();
  return <span className={styles.statusDot} title={t("status.online")} aria-hidden="true" />;
}

export function ProfileMenu({ username, image }: { username: string; image: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { signOut } = useAuth();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const menuId = useId();

  const items = () =>
    Array.from(menuRef.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? []);

  useEffect(() => {
    if (!open) return;
    items()[0]?.focus();
    const onPointerDown = (event: MouseEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    return () => document.removeEventListener("mousedown", onPointerDown);
  }, [open]);

  function close(returnFocus = false) {
    setOpen(false);
    if (returnFocus) triggerRef.current?.focus();
  }

  function go(path: string) {
    close();
    navigate(path);
  }

  async function handleSignOut() {
    close();
    await signOut();
    navigate(ROUTES.home);
  }

  function handleMenuKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    const list = items();
    const index = list.indexOf(document.activeElement as HTMLElement);
    const focusAt = (i: number) => list[(i + list.length) % list.length]?.focus();
    switch (event.key) {
      case "ArrowDown":
        focusAt(index + 1);
        break;
      case "ArrowUp":
        focusAt(index - 1);
        break;
      case "Home":
        focusAt(0);
        break;
      case "End":
        focusAt(list.length - 1);
        break;
      case "Escape":
        close(true);
        break;
      case "Tab":
        close();
        return;
      default:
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
        onClick={() => setOpen((prev) => !prev)}
        onKeyDown={(event) => {
          if (event.key === "ArrowDown" && !open) {
            event.preventDefault();
            setOpen(true);
          }
        }}
      >
        <img src={image} alt="" />
        <StatusDot />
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
          <button type="button" role="menuitem" tabIndex={-1} onClick={() => go(ROUTES.myProfile)}>
            {t("menu.profile")}
          </button>
          <button type="button" role="menuitem" tabIndex={-1} onClick={() => go(ROUTES.settings)}>
            {t("menu.settings")}
          </button>
          <hr role="separator" />
          <button
            type="button"
            role="menuitem"
            tabIndex={-1}
            className={styles.danger}
            onClick={handleSignOut}
          >
            {t("topbar.logout")}
          </button>
        </div>
      )}
    </div>
  );
}
