import { Eraser, Trash2, type LucideIcon, type LucideProps } from 'lucide-react-native';
import { useState, type ComponentType, type ReactElement } from 'react';
import { View } from 'react-native';

import { Text } from '@shared/ui';
import { ConfirmModal } from '@features/settings/view/ConfirmModal';
import {
  buildDangerZoneActions,
  type DangerZoneAction,
  type DangerZoneActionKey,
} from '@features/settings/core/dangerZoneActions';
import { SettingsCard, SettingsRow } from '@features/settings/view/settings/Card';

function taggedIcon(Icon: LucideIcon, testID: string): ComponentType<LucideProps> {
  function Tagged(props: LucideProps): ReactElement {
    return (
      <View testID={testID}>
        <Icon {...props} />
      </View>
    );
  }
  Tagged.displayName = testID;
  return Tagged;
}

const DANGER_ZONE_ICONS: Record<DangerZoneActionKey, ComponentType<LucideProps>> = {
  downloads: taggedIcon(Trash2, 'settings-icon-trash'),
  history: taggedIcon(Eraser, 'settings-icon-eraser'),
};

export interface AccountDangerAction extends Omit<DangerZoneAction, 'key'> {
  key: string;
  icon: ComponentType<LucideProps>;
}

type DangerZoneCardProps = Parameters<typeof buildDangerZoneActions>[0] & {
  accountAction: AccountDangerAction;
};
type Action = AccountDangerAction;

interface DangerZoneRowProps {
  action: Action;
  first: boolean;
  onPress: () => void;
}
interface DangerZoneConfirmProps {
  action: Action;
  visible: boolean;
  onClose: () => void;
}

function statusLabel({ status }: Action['row']): ReactElement | null {
  if (!status) return null;
  return (
    <Text variant="label" tone={status.tone}>
      {status.label}
    </Text>
  );
}

function rowProps(row: Action['row']) {
  return {
    testID: row.testID,
    label: row.label,
    detail: row.detail,
    disabled: row.disabled ?? false,
    tone: 'danger' as const,
    right: statusLabel(row),
  };
}

function DangerZoneRow({ action, first, onPress }: DangerZoneRowProps): ReactElement {
  return (
    <SettingsRow {...rowProps(action.row)} first={first} icon={action.icon} onPress={onPress} />
  );
}

function DangerZoneConfirm({ action, visible, onClose }: DangerZoneConfirmProps): ReactElement {
  return (
    <ConfirmModal {...action.confirm} visible={visible} icon={action.icon} onClose={onClose} />
  );
}

function withIcon(action: DangerZoneAction): Action {
  return { ...action, icon: DANGER_ZONE_ICONS[action.key] };
}

export function DangerZoneCard({ accountAction, ...own }: DangerZoneCardProps): ReactElement {
  const [confirming, setConfirming] = useState<string | null>(null);
  const actions = [
    ...buildDangerZoneActions(own).map(withIcon),
    { ...accountAction, key: `account:${accountAction.key}` },
  ];
  const visibleRows = actions.filter(({ row }) => row.hidden !== true);
  function close(): void {
    setConfirming(null);
  }

  return (
    <>
      <SettingsCard label="Danger zone" danger>
        {visibleRows.map((action, index) => (
          <DangerZoneRow
            key={action.key}
            action={action}
            first={index === 0}
            onPress={() => setConfirming(action.key)}
          />
        ))}
      </SettingsCard>

      {actions.map((action) => (
        <DangerZoneConfirm
          key={action.key}
          action={action}
          visible={confirming === action.key}
          onClose={close}
        />
      ))}
    </>
  );
}
