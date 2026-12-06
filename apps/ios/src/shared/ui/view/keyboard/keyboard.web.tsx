import type { ReactElement, ReactNode } from 'react';
import { View, type StyleProp, type ViewProps, type ViewStyle } from 'react-native';

export function dismissKeyboard(): void {}

export interface DismissKeyboardAreaProps {
  children: ReactNode;
  testID?: string;
  style?: StyleProp<ViewStyle>;
  onDismiss?: () => void;
}

export function DismissKeyboardArea(props: DismissKeyboardAreaProps): ReactElement {
  const { children, testID, style } = props;
  return (
    <View testID={testID} style={style}>
      {children}
    </View>
  );
}

interface PreventableEvent {
  preventDefault: () => void;
}

type MouseDownProps = ViewProps & { onMouseDown: (event: PreventableEvent) => void };

const keepFocusOnMouseDown: MouseDownProps = {
  onMouseDown: (event) => event.preventDefault(),
};

export function KeepInputFocusArea(props: DismissKeyboardAreaProps): ReactElement {
  const { children, testID, style } = props;
  return (
    <View testID={testID} style={style} {...keepFocusOnMouseDown}>
      {children}
    </View>
  );
}

export const keyboardAvoidingBehavior: 'padding' | undefined = undefined;

export const adjustsKeyboardInsets: boolean = false;
