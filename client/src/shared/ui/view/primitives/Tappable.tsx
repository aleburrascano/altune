import type { Ref } from 'react';
import { Pressable } from 'react-native';
import type { GestureResponderEvent, PressableProps, View } from 'react-native';

import type { TrackId } from '@shared/catalog';
import { useUiTelemetry } from '@shared/telemetry';
import { tapAction } from '@shared/ui/core/telemetry/tapAction';

export type TappableProps = Omit<PressableProps, 'onPress'> & {
  action: string;
  trackId?: TrackId;
  ref?: Ref<View>;
  onPress: (event: GestureResponderEvent) => void;
};

export function Tappable({ action, trackId, onPress, disabled, ...rest }: TappableProps) {
  const { recordUserAction } = useUiTelemetry();
  function handlePress(event: GestureResponderEvent) {
    if (disabled === true) {
      return;
    }
    recordUserAction(tapAction(action, trackId));
    onPress(event);
  }
  return <Pressable {...rest} disabled={disabled} onPress={handlePress} />;
}
