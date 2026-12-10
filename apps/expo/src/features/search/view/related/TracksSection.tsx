import type { ComponentProps, ReactElement } from 'react';
import { StyleSheet, View, type StyleProp, type ViewStyle } from 'react-native';

import { Artwork, HorizontalRail, Tappable, Text, radius, spacing } from '@shared/ui';
import { type DetailRoute } from '@features/search/core/detailNavigation';
import { useRelatedCards, type RelatedCardModel } from '@features/search/view/related/useCards';
import { RELATED_CARD_WIDTH, sharedStyles } from '@features/search/view/detailStyles';

function relatedKey(card: RelatedCardModel): string {
  return card.key;
}

interface RelatedCardProps {
  card: RelatedCardModel;
  index: number;
}

interface CardModelProps {
  card: RelatedCardModel;
}
type A11yProps = Pick<
  TappableProps,
  'accessibilityLabel' | 'accessibilityHint' | 'accessibilityRole'
>;
interface PressState {
  pressed: boolean;
}
type TappableProps = ComponentProps<typeof Tappable>;

interface RelatedTracksSectionProps {
  detailRoute: DetailRoute;
}

function RelatedCardSubtitle({ card }: CardModelProps): ReactElement | null {
  return card.subtitle != null && card.subtitle !== '' ? (
    <Text variant="label" tone="secondary" numberOfLines={1}>
      {card.subtitle}
    </Text>
  ) : null;
}

function RelatedCardText({ card }: CardModelProps): ReactElement {
  return (
    <>
      <Text variant="body" numberOfLines={1} style={styles.cardTitle}>
        {card.title}
      </Text>
      <RelatedCardSubtitle card={card} />
    </>
  );
}

function RelatedCardArt({ card }: CardModelProps): ReactElement {
  return (
    <Artwork
      uri={card.imageUrl}
      size={RELATED_CARD_WIDTH}
      radius={radius.md}
      accessibilityLabel={card.title}
    />
  );
}

function relatedCardStyle({ pressed }: PressState): StyleProp<ViewStyle> {
  return [styles.card, pressed ? sharedStyles.pressed : null];
}

function relatedCardA11y(card: RelatedCardModel): A11yProps {
  return {
    accessibilityRole: 'button',
    accessibilityLabel: `Open ${card.title}`,
    accessibilityHint: "Opens the related track's detail",
  };
}

function relatedCardProps({ card, index }: RelatedCardProps): TappableProps {
  return {
    ...relatedCardA11y(card),
    action: 'search.detail.related_track.open',
    testID: `detail-related-${index}`,
    onPress: card.onPress,
    style: relatedCardStyle,
  };
}

function RelatedCard(props: RelatedCardProps): ReactElement {
  return (
    <Tappable {...relatedCardProps(props)}>
      <RelatedCardArt card={props.card} />
      <RelatedCardText card={props.card} />
    </Tappable>
  );
}

export function RelatedTracksSection({
  detailRoute,
}: RelatedTracksSectionProps): ReactElement | null {
  const cards = useRelatedCards(detailRoute);

  if (cards.length === 0) {
    return null;
  }

  return (
    <View testID="detail-related" style={styles.section}>
      <Text variant="label" tone="secondary" style={sharedStyles.sectionTitle}>
        Tracks you might like
      </Text>
      <HorizontalRail
        data={cards}
        keyExtractor={relatedKey}
        renderItem={({ item, index }) => <RelatedCard card={item} index={index} />}
        contentContainerStyle={styles.rail}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  section: { marginTop: spacing['2xl'] },
  rail: { gap: spacing.md, paddingVertical: spacing.sm },
  card: { width: RELATED_CARD_WIDTH, gap: spacing.xs },
  cardTitle: { marginTop: spacing.xs },
});
