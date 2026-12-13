import { SettingRow, SettingSection, useRowIds } from '@features/settings/view/SettingRow';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import type { ThemePreference } from '@shared/devicePrefs';
import { THEME_CHOICES } from '@shared/devicePrefs';

const THEME_LABELS: Readonly<Record<ThemePreference, string>> = {
  system: strings.settings.theme.match.title,
  light: strings.settings.theme.light.title,
  dark: strings.settings.theme.dark.title,
};

interface AppearanceSectionProps {
  theme: ThemePreference;
  onChange: (theme: ThemePreference) => void;
}

export function AppearanceSection({ theme, onChange }: AppearanceSectionProps) {
  const perform = usePerformAction();
  const ids = useRowIds();
  return (
    <SettingSection title={strings.settings.theme.title}>
      <SettingRow
        label={strings.settings.theme.colour.title}
        help={strings.settings.theme.browser.body}
        {...ids}
      >
        <div className="set-radios" role="radiogroup" aria-labelledby={ids.labelId}>
          {THEME_CHOICES.map((choice) => (
            <label key={choice} className="check">
              <input
                type="radio"
                name="theme"
                value={choice}
                checked={theme === choice}
                onChange={() => {
                  perform('settings.theme.pick');
                  onChange(choice);
                }}
              />
              {THEME_LABELS[choice]}
            </label>
          ))}
        </div>
      </SettingRow>
    </SettingSection>
  );
}
