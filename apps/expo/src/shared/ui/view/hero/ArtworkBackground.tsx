import { BlurView } from 'expo-blur';
import { LinearGradient } from 'expo-linear-gradient';
import { StyleSheet, View, useWindowDimensions } from 'react-native';

import { halved, radius, useTheme, withAlpha } from '@shared/ui/view/theme';

const ARTWORK_ZOOM = 1.06;

const styles = StyleSheet.create({
  grid: {
    position: 'absolute',
    flexDirection: 'row',
    flexWrap: 'wrap',
    transform: [{ rotate: '-8deg' }, { scale: ARTWORK_ZOOM }],
  },
});

const COLS = 4;
const ROWS = 4;
const GRID_SCREEN_SCALE = 1.7;
const GRID_TOP_SHIFT_RATIO = 0.16;
const FADE_ALPHA_TOP = 0.3;
const FADE_ALPHA_MIDDLE = 0.5;
const FADE_ALPHA_BOTTOM = 0.96;
const FADE_MIDDLE_STOP = 0.42;
const FADE_BOTTOM_STOP = 0.78;

export function ArtworkBackground() {
  const theme = useTheme();
  const { width, height } = useWindowDimensions();

  const grid = Math.max(width, height) * GRID_SCREEN_SCALE;
  const cell = grid / COLS;
  const canvas = theme.color.canvas;

  const [heroA, heroB] = theme.color.heroGradient;
  const pairs: [string, string][] = [
    [theme.color.accent, heroB],
    [theme.color.success, theme.color.accent],
    [theme.color.warning, theme.color.danger],
    [theme.color.danger, heroA],
    [heroB, theme.color.success],
    [theme.color.warning, theme.color.success],
    [theme.color.accent, theme.color.danger],
    [theme.color.success, theme.color.warning],
  ];

  return (
    <View style={StyleSheet.absoluteFill} pointerEvents="none">
      <View
        style={[
          styles.grid,
          {
            top: halved(height - grid) - height * GRID_TOP_SHIFT_RATIO,
            left: halved(width - grid),
            width: grid,
            height: grid,
          },
        ]}
      >
        {Array.from({ length: COLS * ROWS }).map((_, i) => {
          const [start, end] = pairs[i % pairs.length] ?? [theme.color.accent, theme.color.accent];
          return (
            <View key={i} style={{ width: cell, height: cell, padding: 4 }}>
              <LinearGradient
                colors={[start, end]}
                start={{ x: 0, y: 0 }}
                end={{ x: 1, y: 1 }}
                style={{ flex: 1, borderRadius: radius.md, opacity: 0.85 }}
              />
            </View>
          );
        })}
      </View>
      <BlurView intensity={48} tint="dark" style={StyleSheet.absoluteFill} />
      <LinearGradient
        colors={[
          withAlpha(canvas, FADE_ALPHA_TOP),
          withAlpha(canvas, FADE_ALPHA_MIDDLE),
          withAlpha(canvas, FADE_ALPHA_BOTTOM),
          canvas,
        ]}
        locations={[0, FADE_MIDDLE_STOP, FADE_BOTTOM_STOP, 1]}
        style={StyleSheet.absoluteFill}
      />
    </View>
  );
}
