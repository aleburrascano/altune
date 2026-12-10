import { useEffect } from 'react';
import type { ReactNode } from 'react';
import { View } from 'react-native';
import type { StyleProp, ViewStyle } from 'react-native';

import { useUiTelemetry } from '@shared/telemetry';
import type { Theme } from '@shared/ui/core/theme/theme';
import { radius, spacing } from '@shared/ui/core/theme/tokens';
import { useTheme } from '@shared/ui/view/theme/useTheme';
import { Text } from '@shared/ui/view/primitives/Text';

type BannerTone = 'danger' | 'info';

interface BannerBase {
  children: ReactNode;
  style?: StyleProp<ViewStyle>;
  testID?: string;
}

export type BannerProps =
  | (BannerBase & { tone?: 'info' })
  | (BannerBase & { tone: 'danger'; surface: string });

const MAX_FAILURE_MESSAGE = 200;

function edgeColor(theme: Theme, tone: BannerTone): string {
  switch (tone) {
    case 'danger':
      return theme.color.danger;
    case 'info':
      return theme.color.accent;
  }
}

function useRecordDangerFailure(props: BannerProps): void {
  const { recordFailureShown } = useUiTelemetry();
  const surface = props.tone === 'danger' ? props.surface : null;
  const { children } = props;
  const message = typeof children === 'string' ? children.slice(0, MAX_FAILURE_MESSAGE) : '';
  useEffect(() => {
    if (surface !== null) recordFailureShown({ surface, message });
  }, [recordFailureShown, surface, message]);
}

function bannerBoxStyle(theme: Theme, tone: BannerTone): ViewStyle {
  return {
    backgroundColor: theme.color.surface1,
    borderLeftWidth: 3,
    borderLeftColor: edgeColor(theme, tone),
    borderRadius: radius.md,
    paddingVertical: spacing.md,
    paddingHorizontal: spacing.md,
  };
}

interface BannerContentProps {
  children: ReactNode;
}

function BannerContent({ children }: BannerContentProps): ReactNode {
  if (typeof children !== 'string') return children;
  return (
    <Text variant="label" tone="secondary">
      {children}
    </Text>
  );
}

export function Banner(props: BannerProps) {
  const { children, tone = 'info', style, testID } = props;
  const theme = useTheme();
  useRecordDangerFailure(props);
  return (
    <View testID={testID} style={[bannerBoxStyle(theme, tone), style]}>
      <BannerContent>{children}</BannerContent>
    </View>
  );
}
