import { useState, type ReactElement, type ReactNode } from 'react';
import { Animated, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Image } from 'expo-image';
import { LinearGradient } from 'expo-linear-gradient';

import {
  type ContextMenuItem,
  useWideWebLayout,
  useTheme,
  type Theme,
  spacing,
  withAlpha,
  Text,
} from '@shared/ui';
import { DetailTopBar, type DetailTopBarProps } from '@features/search/view/detail/TopBar';
import { DetailBodyLayout } from '@features/search/view/detail/BodyLayout';
import { DETAIL_GUTTER } from '@features/search/view/detailStyles';

const BANNER_HEIGHT = 318;
const BAR_HEIGHT = 52;
const SCROLL_TAIL = 140;
const CHROME_FADE_DISTANCE = 40;

export interface DetailChrome {
  title: string;
  secondary?: ReactNode;
  artworkUrl: string | null;
  onBack: () => void;
}

export type DetailScaffoldProps = DetailChrome & {
  actions: ReactNode;
  facts?: ReactNode;
  menuItems?: readonly ContextMenuItem[];
  children: ReactNode;
};

interface ChromeOpacityInput {
  scrollY: Animated.Value;
  bannerHeight: number;
  insetTop: number;
}

function chromeInterpolation(barTop: number) {
  return {
    inputRange: [barTop - CHROME_FADE_DISTANCE, barTop],
    outputRange: [0, 1],
    extrapolate: 'clamp' as const,
  };
}

function chromeOpacityFor(input: ChromeOpacityInput): Animated.AnimatedInterpolation<number> {
  const barTop = input.bannerHeight - BAR_HEIGHT - input.insetTop;
  return input.scrollY.interpolate(chromeInterpolation(barTop));
}

interface ScaffoldChrome {
  bannerHeight: number;
  insetTop: number;
  chromeOpacity: Animated.AnimatedInterpolation<number>;
  scrollY: Animated.Value;
}

function useScaffoldChrome(): ScaffoldChrome {
  const insets = useSafeAreaInsets();
  const [scrollY] = useState(() => new Animated.Value(0));
  const bannerHeight = BANNER_HEIGHT + insets.top;
  const chromeOpacity = chromeOpacityFor({ scrollY, bannerHeight, insetTop: insets.top });
  return { bannerHeight, insetTop: insets.top, chromeOpacity, scrollY };
}

interface ScaffoldRootProps {
  children: ReactNode;
}

function ScaffoldRoot({ children }: ScaffoldRootProps): ReactElement {
  const canvas = useTheme().color.canvas;
  return (
    <View testID="detail-header" style={[styles.root, { backgroundColor: canvas }]}>
      {children}
    </View>
  );
}

function scrollHandler(scrollY: Animated.Value) {
  return Animated.event([{ nativeEvent: { contentOffset: { y: scrollY } } }], {
    useNativeDriver: true,
  });
}

function scrollViewProps(scrollY: Animated.Value) {
  return {
    showsVerticalScrollIndicator: false,
    scrollEventThrottle: 16,
    contentContainerStyle: styles.content,
    onScroll: scrollHandler(scrollY),
  };
}

type ScrollingContentProps = DetailScaffoldProps & { scrollY: Animated.Value; height: number };

function WideScrollingBody(props: ScrollingContentProps): ReactElement {
  return (
    <DetailBodyLayout
      hero={<DetailHeroBanner {...props} />}
      actions={props.actions}
      facts={props.facts}
    >
      {props.children}
    </DetailBodyLayout>
  );
}

function CompactScrollingBody(props: ScrollingContentProps): ReactElement {
  return (
    <>
      <DetailHeroBanner {...props} />
      <DetailBodyLayout actions={props.actions} facts={props.facts}>
        {props.children}
      </DetailBodyLayout>
    </>
  );
}

function ScrollingContent(props: ScrollingContentProps): ReactElement {
  const wide = useWideWebLayout();
  return (
    <Animated.ScrollView {...scrollViewProps(props.scrollY)}>
      {wide ? <WideScrollingBody {...props} /> : <CompactScrollingBody {...props} />}
    </Animated.ScrollView>
  );
}

interface ChromeFillProps {
  height: number;
  opacity: Animated.AnimatedInterpolation<number>;
}

function chromeColorStyle(theme: Theme) {
  return { backgroundColor: theme.color.canvas, borderBottomColor: theme.color.border };
}

function chromeMetricStyle(props: ChromeFillProps) {
  return { height: props.height, opacity: props.opacity };
}

function ChromeFill(props: ChromeFillProps): ReactElement {
  const theme = useTheme();
  return (
    <Animated.View
      pointerEvents="none"
      style={[styles.barFill, chromeColorStyle(theme), chromeMetricStyle(props)]}
    />
  );
}

function topBarProps(props: DetailScaffoldProps, chrome: ScaffoldChrome): DetailTopBarProps {
  return {
    title: props.title,
    onBack: props.onBack,
    menuItems: props.menuItems,
    top: chrome.insetTop,
    height: BAR_HEIGHT,
    chromeOpacity: chrome.chromeOpacity,
  };
}

export function DetailScaffold(props: DetailScaffoldProps): ReactElement {
  const chrome = useScaffoldChrome();
  return (
    <ScaffoldRoot>
      <ScrollingContent {...props} scrollY={chrome.scrollY} height={chrome.bannerHeight} />
      <ChromeFill height={chrome.insetTop + BAR_HEIGHT} opacity={chrome.chromeOpacity} />
      <DetailTopBar {...topBarProps(props, chrome)} />
    </ScaffoldRoot>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1 },
  content: { paddingBottom: SCROLL_TAIL },
  barFill: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
});

const GRADIENT_UPPER_STOP = 0.24;
const GRADIENT_MIDDLE_STOP = 0.54;
const GRADIENT_LOWER_STOP = 0.86;
const GRADIENT_LOCATIONS = [
  0,
  GRADIENT_UPPER_STOP,
  GRADIENT_MIDDLE_STOP,
  GRADIENT_LOWER_STOP,
  1,
] as const;

const SCRIM_ALPHA_TOP = 0.55;
const SCRIM_ALPHA_UPPER = 0.1;
const SCRIM_ALPHA_LOWER = 0.34;
const SCRIM_ALPHA_BOTTOM = 0.9;

function bannerGradientColors(canvas: string): readonly [string, string, ...string[]] {
  return [
    withAlpha(canvas, SCRIM_ALPHA_TOP),
    withAlpha(canvas, SCRIM_ALPHA_UPPER),
    withAlpha(canvas, SCRIM_ALPHA_LOWER),
    withAlpha(canvas, SCRIM_ALPHA_BOTTOM),
    canvas,
  ];
}

function gradientProps(canvas: string) {
  return {
    colors: bannerGradientColors(canvas),
    locations: GRADIENT_LOCATIONS,
    style: StyleSheet.absoluteFill,
    pointerEvents: 'none' as const,
  };
}

interface BannerGradientProps {
  canvas: string;
}

function BannerGradient({ canvas }: BannerGradientProps): ReactElement {
  return <LinearGradient {...gradientProps(canvas)} />;
}

interface BannerImageProps {
  title: string;
  artworkUrl: string | null;
}

function imageProps(props: BannerImageProps) {
  return {
    testID: 'detail-artwork',
    source: props.artworkUrl != null ? { uri: props.artworkUrl } : null,
    style: StyleSheet.absoluteFill,
    contentFit: 'cover' as const,
    transition: 200,
    accessibilityLabel: props.title,
  };
}

function BannerImage(props: BannerImageProps): ReactElement {
  return <Image {...imageProps(props)} />;
}

interface BannerTextProps {
  title: string;
  secondary?: ReactNode;
}

function BannerText({ title, secondary }: BannerTextProps): ReactElement {
  return (
    <View style={heroBannerStyles.bannerText}>
      <Text testID="detail-banner-title" variant="editorial" numberOfLines={2}>
        {title}
      </Text>
      {secondary != null ? <View style={heroBannerStyles.secondary}>{secondary}</View> : null}
    </View>
  );
}

interface DetailHeroBannerProps {
  title: string;
  secondary?: ReactNode;
  artworkUrl: string | null;
  height: number;
}

function DetailHeroBanner(props: DetailHeroBannerProps): ReactElement {
  const canvas = useTheme().color.canvas;
  return (
    <View style={[heroBannerStyles.banner, { height: props.height }]}>
      <BannerImage title={props.title} artworkUrl={props.artworkUrl} />
      <BannerGradient canvas={canvas} />
      <BannerText title={props.title} secondary={props.secondary} />
    </View>
  );
}

const heroBannerStyles = StyleSheet.create({
  banner: { width: '100%', justifyContent: 'flex-end' },
  bannerText: { paddingHorizontal: DETAIL_GUTTER, paddingBottom: DETAIL_GUTTER },
  secondary: { marginTop: spacing.xs, alignSelf: 'flex-start' },
});
