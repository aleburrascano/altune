import { useEffect } from 'react';
import { Animated } from 'react-native';

export type PulseStarter = (value: Animated.Value) => () => void;

const PULSE_HALF_MS = 720;
const PULSE_LOW = 0.45;

function startPulseLoop(value: Animated.Value): () => void {
  const loop = Animated.loop(
    Animated.sequence([
      Animated.timing(value, { toValue: 1, duration: PULSE_HALF_MS, useNativeDriver: true }),
      Animated.timing(value, {
        toValue: PULSE_LOW,
        duration: PULSE_HALF_MS,
        useNativeDriver: true,
      }),
    ]),
  );
  loop.start();
  return () => loop.stop();
}

export function usePulseLoop(value: Animated.Value, start: PulseStarter = startPulseLoop): void {
  useEffect(() => start(value), [value, start]);
}
