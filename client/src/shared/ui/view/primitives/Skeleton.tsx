import { useEffect, useState } from 'react';
import { Animated } from 'react-native';
import type { DimensionValue, StyleProp, ViewStyle } from 'react-native';

import { useReduceMotion } from '@shared/ui/view/motion/useMotion';
import { radius as radiusTokens } from '@shared/ui/core/theme/tokens';
import { useTheme } from '@shared/ui/view/theme/useTheme';

export interface SkeletonProps {
  width?: DimensionValue;
  height?: number;
  radius?: number;
  style?: StyleProp<ViewStyle>;
}

const DEFAULT_SKELETON_HEIGHT = 16;
const SKELETON_DIM_OPACITY = 0.5;

export function Skeleton({
  width = '100%',
  height = DEFAULT_SKELETON_HEIGHT,
  radius = radiusTokens.sm,
  style,
}: SkeletonProps) {
  const theme = useTheme();
  const reduceMotion = useReduceMotion();
  const [opacity] = useState(() => new Animated.Value(SKELETON_DIM_OPACITY));

  useEffect(() => {
    if (reduceMotion) {
      opacity.setValue(SKELETON_DIM_OPACITY);
      return;
    }
    const loop = Animated.loop(
      Animated.sequence([
        Animated.timing(opacity, { toValue: 1, duration: 800, useNativeDriver: true }),
        Animated.timing(opacity, { toValue: 0.5, duration: 800, useNativeDriver: true }),
      ]),
    );
    loop.start();
    return () => loop.stop();
  }, [reduceMotion, opacity]);

  return (
    <Animated.View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={[
        { width, height, borderRadius: radius, backgroundColor: theme.color.surface2, opacity },
        style,
      ]}
    />
  );
}
