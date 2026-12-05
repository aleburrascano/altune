import { useEffect, useState } from 'react';
import { Animated } from 'react-native';

import { useMotionPreference } from '@shared/ui/view/motion/MotionPreferenceProvider';

export function useReduceMotion(): boolean {
  const preference = useMotionPreference();
  const [reduced, setReduced] = useState(false);

  useEffect(() => {
    let active = true;
    void preference.isReduced().then((value) => {
      if (active) {
        setReduced(value);
      }
    });
    const unsubscribe = preference.onChange(setReduced);
    return () => {
      active = false;
      unsubscribe();
    };
  }, [preference]);

  return reduced;
}

const SPRING = { stiffness: 280, damping: 18, mass: 0.6, useNativeDriver: true };

const DEFAULT_PRESSED_SCALE = 0.97;

export function usePressScale(pressedScale = DEFAULT_PRESSED_SCALE) {
  const reduceMotion = useReduceMotion();
  const [scale] = useState(() => new Animated.Value(1));

  function onPressIn() {
    if (reduceMotion) return;
    Animated.spring(scale, { toValue: pressedScale, ...SPRING }).start();
  }

  function onPressOut() {
    if (reduceMotion) return;
    Animated.spring(scale, { toValue: 1, ...SPRING }).start();
  }

  const animatedStyle = { transform: [{ scale }] };

  return { onPressIn, onPressOut, animatedStyle };
}
