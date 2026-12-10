import type { ReactElement, ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { useWideWebLayout, spacing } from '@shared/ui';
import { DETAIL_GUTTER, WIDE_LEFT_COLUMN_WIDTH } from '@features/search/view/detailStyles';

interface DetailBodyLayoutProps {
  hero?: ReactNode;
  actions: ReactNode;
  facts?: ReactNode;
  children: ReactNode;
}

type CompactBodyProps = Omit<DetailBodyLayoutProps, 'hero'>;

function CompactBody(props: CompactBodyProps): ReactElement {
  return (
    <View testID="detail-body" style={bodyLayoutStyles.body}>
      {props.actions}
      {props.facts}
      {props.children}
    </View>
  );
}

type WideLeftColumnProps = Pick<DetailBodyLayoutProps, 'hero' | 'actions'>;

function WideLeftColumn({ hero, actions }: WideLeftColumnProps): ReactElement {
  return (
    <View testID="detail-body-left" style={bodyLayoutStyles.left}>
      {hero}
      {actions}
    </View>
  );
}

interface WideRightColumnProps {
  facts: ReactNode;
  children: ReactNode;
}

function WideRightColumn({ facts, children }: WideRightColumnProps): ReactElement {
  return (
    <View testID="detail-body-right" style={bodyLayoutStyles.right}>
      {facts}
      {children}
    </View>
  );
}

function WideBody(props: DetailBodyLayoutProps): ReactElement {
  return (
    <View testID="detail-body-wide" style={bodyLayoutStyles.wideBody}>
      <WideLeftColumn hero={props.hero} actions={props.actions} />
      <WideRightColumn facts={props.facts}>{props.children}</WideRightColumn>
    </View>
  );
}

export function DetailBodyLayout(props: DetailBodyLayoutProps): ReactElement {
  const wide = useWideWebLayout();
  if (wide && props.hero != null) return <WideBody {...props} />;
  return (
    <CompactBody actions={props.actions} facts={props.facts}>
      {props.children}
    </CompactBody>
  );
}

const bodyLayoutStyles = StyleSheet.create({
  body: { paddingHorizontal: DETAIL_GUTTER },
  wideBody: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    gap: spacing.xl,
    paddingHorizontal: DETAIL_GUTTER,
  },
  left: { width: WIDE_LEFT_COLUMN_WIDTH, flexShrink: 0 },
  right: { flex: 1, minWidth: 0 },
});
