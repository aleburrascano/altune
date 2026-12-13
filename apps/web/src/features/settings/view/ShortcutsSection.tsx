import { SettingRow, SettingSection, useRowIds } from '@features/settings/view/SettingRow';
import { strings } from '@generated/strings';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { useId } from 'react';

interface ShortcutsSectionProps {
  shortcuts: ShortcutsPreference;
  onChange: (shortcuts: ShortcutsPreference) => void;
}

export function ShortcutsSection({ shortcuts, onChange }: ShortcutsSectionProps) {
  const ids = useRowIds();
  const switchId = useId();
  return (
    <SettingSection title={strings.settings.keyboard.title}>
      <SettingRow
        label={strings.settings.keyboard.shortcuts.title}
        help={strings.settings.keyboard.shortcuts.body}
        labelFor={switchId}
        {...ids}
      >
        <input
          id={switchId}
          type="checkbox"
          className="set-check"
          checked={shortcuts === 'on'}
          aria-describedby={ids.helpId}
          onChange={(event) => {
            onChange(event.target.checked ? 'on' : 'off');
          }}
        />
      </SettingRow>
    </SettingSection>
  );
}
