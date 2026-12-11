import type { ThemePreference } from '@shared/devicePrefs';
import { THEME_CHOICES } from '@shared/devicePrefs';

const THEME_LABELS: Readonly<Record<ThemePreference, string>> = {
  system: 'Match my device',
  light: 'Light',
  dark: 'Dark',
};

interface AppearanceSectionProps {
  theme: ThemePreference;
  onChange: (theme: ThemePreference) => void;
}

export function AppearanceSection({ theme, onChange }: AppearanceSectionProps) {
  return (
    <fieldset className="grid gap-2">
      <legend className="section-title">Theme</legend>
      <p className="muted">Saved on this browser only.</p>
      {THEME_CHOICES.map((choice) => (
        <label key={choice} className="nav-link gap-2">
          <input
            type="radio"
            name="theme"
            value={choice}
            checked={theme === choice}
            onChange={() => {
              onChange(choice);
            }}
          />
          {THEME_LABELS[choice]}
        </label>
      ))}
    </fieldset>
  );
}
