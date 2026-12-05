import type { GestureResponderEvent } from 'react-native';

export function stopRowPress(event: GestureResponderEvent | undefined): void {
  if (event !== undefined && typeof event.stopPropagation === 'function') {
    event.stopPropagation();
  }
}
