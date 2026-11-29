import type { RankRange } from "../../../data/filters";
import { RANK_TIERS } from "../../../data/ranks";
import { useTranslation } from "../../../i18n";
import type { TranslationKey } from "../../../i18n/translate";
import { cx } from "../../../utils/cx";
import styles from "./RankRangeSlider.module.css";

const MAX = RANK_TIERS.length - 1;
/** Centre of a native range thumb at `index` (thumb width is --thumb in the CSS). */
const at = (index: number) => `calc(var(--thumb) / 2 + (100% - var(--thumb)) * ${index / MAX})`;

export interface RankRangeSliderProps {
  value: RankRange;
  onChange: (value: RankRange) => void;
}

/** Two-thumb slider over the rank tiers (Iron … Challenger) with tier emblems below. */
export function RankRangeSlider({ value: [min, max], onChange }: RankRangeSliderProps) {
  const { t } = useTranslation();
  const tierName = (index: number) => t(`rank.${RANK_TIERS[index]}` as TranslationKey);

  return (
    <div className={styles.slider}>
      <p className={styles.value}>
        {min === max ? tierName(min) : `${tierName(min)} – ${tierName(max)}`}
      </p>
      <div className={styles.track}>
        <span className={styles.fill} style={{ left: at(min), right: `calc(100% - ${at(max)})` }} />
        <input
          type="range"
          min={0}
          max={MAX}
          step={1}
          value={min}
          aria-label={t("sidebar.rankMin")}
          aria-valuetext={tierName(min)}
          // When both thumbs sit at the far right, keep the lower one on top so it can still move.
          className={cx(min === MAX && styles.onTop)}
          onChange={(event) => onChange([Math.min(Number(event.target.value), max), max])}
        />
        <input
          type="range"
          min={0}
          max={MAX}
          step={1}
          value={max}
          aria-label={t("sidebar.rankMax")}
          aria-valuetext={tierName(max)}
          onChange={(event) => onChange([min, Math.max(Number(event.target.value), min)])}
        />
      </div>
      <div className={styles.emblems} aria-hidden="true">
        {RANK_TIERS.map((tier, index) => (
          <img
            key={tier}
            src={`/ranks/${tier}.png`}
            alt=""
            title={tierName(index)}
            className={cx(index >= min && index <= max && styles.inRange)}
            style={{ left: at(index) }}
          />
        ))}
      </div>
    </div>
  );
}
