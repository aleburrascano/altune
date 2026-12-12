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
  return (
    <fieldset className="grid gap-2">
      <legend className="section-title">{strings.settings.theme.title}</legend>
      <p className="muted">{strings.settings.theme.browser.body}</p>
      {THEME_CHOICES.map((choice) => (
        <label key={choice} className="nav-link gap-2">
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
    </fieldset>
  );
}
