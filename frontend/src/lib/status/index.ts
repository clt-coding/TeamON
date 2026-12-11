import type { TranslationKey } from "../../i18n";
import type { PresenceStatus } from "../api";
import type { UserStatus } from "../../types";

export type StatusOption = {
  value: UserStatus;
  labelKey: TranslationKey;
  hintKey?: TranslationKey;
};

/** The statuses in menu order; a divider follows the first one. */
export const STATUS_OPTIONS: StatusOption[] = [
  { value: "online", labelKey: "status.online" },
  { value: "idle", labelKey: "status.idle" },
  { value: "dnd", labelKey: "status.dnd", hintKey: "status.dndHint" },
  { value: "invisible", labelKey: "status.invisible", hintKey: "status.invisibleHint" },
];

export const statusLabelKey = (status: UserStatus): TranslationKey =>
  STATUS_OPTIONS.find((option) => option.value === status)!.labelKey;

const API_STATUS: Record<UserStatus, PresenceStatus> = {
  online: "ONLINE",
  idle: "AWAY",
  dnd: "DND",
  invisible: "INVISIBLE",
};

export const statusToApi = (status: UserStatus): PresenceStatus => API_STATUS[status];
export const statusFromApi = (status: PresenceStatus): UserStatus =>
  (Object.keys(API_STATUS) as UserStatus[]).find((key) => API_STATUS[key] === status) ?? "online";
