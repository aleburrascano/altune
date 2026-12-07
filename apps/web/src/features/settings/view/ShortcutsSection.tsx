import { useId } from 'react';
import type { ShortcutsPreference } from '@shared/devicePrefs';

interface ShortcutsSectionProps {
  shortcuts: ShortcutsPreference;
  onChange: (shortcuts: ShortcutsPreference) => void;
}

export function ShortcutsSection({ shortcuts, onChange }: ShortcutsSectionProps) {
  const hintId = useId();
  return (
    <section className="grid gap-2" aria-labelledby={`${hintId}-title`}>
      <h2 id={`${hintId}-title`} className="section-title">
        Keyboard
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
        Player keyboard shortcuts
      </label>
      <p id={hintId} className="muted">
        Single keys such as K, N, P, J, L, S, R, Q and the space bar control the player. Turn them
        off if they get in the way of speech input or a screen reader. Saved on this browser only.
      </p>
    </section>
  );
}
