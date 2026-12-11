import { strings } from '@generated/strings';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { useId } from 'react';

interface ShortcutsSectionProps {
  shortcuts: ShortcutsPreference;
  onChange: (shortcuts: ShortcutsPreference) => void;
}

export function ShortcutsSection({ shortcuts, onChange }: ShortcutsSectionProps) {
  const hintId = useId();
  return (
    <section className="grid gap-2" aria-labelledby={`${hintId}-title`}>
      <h2 id={`${hintId}-title`} className="section-title">
        {strings.settings.keyboard.title}
      </h2>
      <label className="nav-link gap-2">
        <input
          type="checkbox"
          checked={shortcuts === 'on'}
          aria-describedby={hintId}
          onChange={(event) => {
            onChange(event.target.checked ? 'on' : 'off');
          }}
        />
        {strings.settings.keyboard.shortcuts.title}
      </label>
      <p id={hintId} className="muted">
        {strings.settings.keyboard.shortcuts.body}
      </p>
    </section>
  );
}
